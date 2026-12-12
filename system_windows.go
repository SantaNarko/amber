package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// ---------- battery ----------

type Battery struct {
	Has      bool `json:"has"`
	Pct      int  `json:"pct"`
	Charging bool `json:"charging"`
	Plugged  bool `json:"plugged"`
	Mins     int  `json:"mins"` // remaining minutes, -1 unknown
	Saver    bool `json:"saver"`
}

func battery() Battery {
	var s struct {
		AC, Flag, Pct, Sys byte
		Life, Full         uint32
	}
	pGetSystemPowerStatus.Call(uintptr(unsafe.Pointer(&s)))
	b := Battery{Has: s.Flag != 128 && s.Flag != 255 && s.Pct <= 100, Pct: int(s.Pct), Plugged: s.AC == 1,
		Charging: s.Flag&8 != 0, Mins: -1, Saver: s.Sys == 1}
	if s.Life != 0xFFFFFFFF {
		b.Mins = int(s.Life / 60)
	}
	return b
}

// ---------- Wi-Fi (Native WLAN API) ----------

var (
	wlanapi                      = windows.NewLazySystemDLL("wlanapi.dll")
	pWlanOpenHandle              = wlanapi.NewProc("WlanOpenHandle")
	pWlanEnumInterfaces          = wlanapi.NewProc("WlanEnumInterfaces")
	pWlanQueryInterface          = wlanapi.NewProc("WlanQueryInterface")
	pWlanGetAvailableNetworkList = wlanapi.NewProc("WlanGetAvailableNetworkList")
	pWlanConnect                 = wlanapi.NewProc("WlanConnect")
	pWlanDisconnect              = wlanapi.NewProc("WlanDisconnect")
	pWlanScan                    = wlanapi.NewProc("WlanScan")
	pWlanFreeMemory              = wlanapi.NewProc("WlanFreeMemory")
	wlanMu                       sync.Mutex
	wlanH                        uintptr
)

type WifiNet struct {
	SSID      string `json:"ssid"`
	Signal    int    `json:"signal"`
	Secure    bool   `json:"secure"`
	Connected bool   `json:"connected"`
	Known     bool   `json:"known"`
	Profile   string `json:"profile"`
}

type Wifi struct {
	Has       bool      `json:"has"`
	Connected bool      `json:"connected"`
	SSID      string    `json:"ssid"`
	Signal    int       `json:"signal"`
	Ethernet  bool      `json:"ethernet"`
	Nets      []WifiNet `json:"nets,omitempty"`
}

func wlanHandle() uintptr {
	if wlanH != 0 {
		return wlanH
	}
	if pWlanOpenHandle.Find() != nil {
		return 0
	}
	var ver uint32
	var h uintptr
	if r, _, _ := pWlanOpenHandle.Call(2, 0, uintptr(unsafe.Pointer(&ver)), uintptr(unsafe.Pointer(&h))); r != 0 {
		return 0
	}
	wlanH = h
	return h
}

func wlanIface() (GUID, bool) {
	h := wlanHandle()
	if h == 0 {
		return GUID{}, false
	}
	var list uintptr
	if r, _, _ := pWlanEnumInterfaces.Call(h, 0, uintptr(unsafe.Pointer(&list))); r != 0 || list == 0 {
		return GUID{}, false
	}
	defer pWlanFreeMemory.Call(list)
	n := *(*uint32)(unsafe.Pointer(list))
	if n == 0 {
		return GUID{}, false
	}
	return *(*GUID)(unsafe.Pointer(list + 8)), true
}

func ssidString(p uintptr) string {
	l := *(*uint32)(unsafe.Pointer(p))
	if l > 32 {
		l = 32
	}
	b := unsafe.Slice((*byte)(unsafe.Pointer(p+4)), l)
	return string(b)
}

func wifiState(withList bool) Wifi {
	wlanMu.Lock()
	defer wlanMu.Unlock()
	w := Wifi{Ethernet: ethernetUp()}
	g, ok := wlanIface()
	if !ok {
		return w
	}
	w.Has = true
	var size uint32
	var data uintptr
	if r, _, _ := pWlanQueryInterface.Call(wlanH, uintptr(unsafe.Pointer(&g)), 7, 0,
		uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&data)), 0); r == 0 && data != 0 {
		state := *(*uint32)(unsafe.Pointer(data))
		if state == 1 { // wlan_interface_state_connected
			w.Connected = true
			w.SSID = ssidString(data + 520)
			w.Signal = int(*(*uint32)(unsafe.Pointer(data + 576)))
		}
		pWlanFreeMemory.Call(data)
	}
	if withList {
		var list uintptr
		if r, _, _ := pWlanGetAvailableNetworkList.Call(wlanH, uintptr(unsafe.Pointer(&g)), 0, 0, uintptr(unsafe.Pointer(&list))); r == 0 && list != 0 {
			n := *(*uint32)(unsafe.Pointer(list))
			seen := map[string]int{}
			for i := uint32(0); i < n && i < 200; i++ {
				e := list + 8 + uintptr(i)*628
				ssid := ssidString(e + 512)
				if ssid == "" {
					continue
				}
				flags := *(*uint32)(unsafe.Pointer(e + 620))
				net := WifiNet{
					SSID:      ssid,
					Profile:   readWString(e),
					Signal:    int(*(*uint32)(unsafe.Pointer(e + 604))),
					Secure:    *(*int32)(unsafe.Pointer(e + 608)) != 0,
					Connected: flags&1 != 0,
					Known:     flags&2 != 0,
				}
				if j, ok := seen[ssid]; ok {
					o := &w.Nets[j]
					if net.Connected {
						o.Connected = true
					}
					if net.Known && !o.Known {
						o.Known, o.Profile = true, net.Profile
					}
					if net.Signal > o.Signal {
						o.Signal = net.Signal
					}
					continue
				}
				seen[ssid] = len(w.Nets)
				w.Nets = append(w.Nets, net)
			}
			pWlanFreeMemory.Call(list)
		}
		pWlanScan.Call(wlanH, uintptr(unsafe.Pointer(&g)), 0, 0, 0)
	}
	return w
}

func wifiConnect(profile string) bool {
	wlanMu.Lock()
	defer wlanMu.Unlock()
	g, ok := wlanIface()
	if !ok || profile == "" {
		return false
	}
	type params struct {
		Mode    uint32
		_       uint32
		Profile *uint16
		SSID    uintptr
		BSSIDs  uintptr
		BssType uint32
		Flags   uint32
	}
	p := params{Mode: 0, Profile: u16(profile), BssType: 1}
	r, _, _ := pWlanConnect.Call(wlanH, uintptr(unsafe.Pointer(&g)), uintptr(unsafe.Pointer(&p)), 0)
	return r == 0
}

func wifiDisconnect() {
	wlanMu.Lock()
	defer wlanMu.Unlock()
	if g, ok := wlanIface(); ok {
		pWlanDisconnect.Call(wlanH, uintptr(unsafe.Pointer(&g)), 0)
	}
}

// ethernetUp reports whether a wired adapter is connected.
func ethernetUp() bool {
	ifs, err := netInterfaces()
	if err != nil {
		return false
	}
	return ifs
}

// ---------- volume (Core Audio, on the COM thread) ----------

var (
	clsidMMDeviceEnumerator = GUID{0xBCDE0395, 0xE52F, 0x467C, [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidIMMDeviceEnumerator  = GUID{0xA95664D2, 0x9614, 0x4F35, [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidIAudioEndpointVolume = GUID{0x5CDF2C82, 0x841E, 0x4546, [8]byte{0x97, 0x22, 0x0C, 0xF7, 0x40, 0x78, 0x22, 0x9A}}
	keyFriendly             = struct {
		G   GUID
		Pid uint32
	}{GUID{0xa45c254e, 0xdf1c, 0x4efd, [8]byte{0x80, 0x20, 0x67, 0xd1, 0x46, 0xa8, 0x50, 0xe0}}, 14}
	volEP      uintptr
	volDevName string
	volChecked time.Time
)

type Volume struct {
	Has    bool    `json:"has"`
	Level  float64 `json:"level"`
	Muted  bool    `json:"muted"`
	Device string  `json:"device"`
}

func volEndpoint() uintptr {
	if volEP != 0 && time.Since(volChecked) < 3*time.Second {
		return volEP
	}
	volChecked = time.Now()
	var enum uintptr
	if hr, _, _ := pCoCreateInst.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, 0x17,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enum))); hr != 0 || enum == 0 {
		return volEP
	}
	defer comRelease(enum)
	var dev uintptr
	if comCall(enum, 4, 0, 1, uintptr(unsafe.Pointer(&dev))) != 0 || dev == 0 {
		return volEP
	}
	defer comRelease(dev)
	var ep uintptr
	if comCall(dev, 3, uintptr(unsafe.Pointer(&iidIAudioEndpointVolume)), 0x17, 0, uintptr(unsafe.Pointer(&ep))) != 0 {
		return volEP
	}
	comRelease(volEP)
	volEP = ep
	var store uintptr
	if comCall(dev, 4, 0, uintptr(unsafe.Pointer(&store))) == 0 && store != 0 {
		var pv [24]byte
		if comCall(store, 5, uintptr(unsafe.Pointer(&keyFriendly)), uintptr(unsafe.Pointer(&pv))) == 0 {
			if *(*uint16)(unsafe.Pointer(&pv[0])) == 31 {
				volDevName = readWString(*(*uintptr)(unsafe.Pointer(&pv[8])))
			}
			pPropVariantClr.Call(uintptr(unsafe.Pointer(&pv)))
		}
		comRelease(store)
	}
	return volEP
}

func getVolume() Volume {
	var v Volume
	com(func() {
		ep := volEndpoint()
		if ep == 0 {
			return
		}
		var level float32
		var mute int32
		if comCall(ep, 9, uintptr(unsafe.Pointer(&level))) != 0 {
			volEP = 0
			return
		}
		comCall(ep, 15, uintptr(unsafe.Pointer(&mute)))
		v = Volume{Has: true, Level: math.Round(float64(level)*100) / 100, Muted: mute != 0, Device: volDevName}
	})
	return v
}

func setVolume(level float64, mute int) {
	com(func() {
		ep := volEndpoint()
		if ep == 0 {
			return
		}
		if level >= 0 {
			level = math.Max(0, math.Min(1, level))
			comCall(ep, 7, uintptr(math.Float32bits(float32(level))), 0)
			if level > 0 && mute < 0 {
				comCall(ep, 14, 0, 0)
			}
		}
		if mute >= 0 {
			comCall(ep, 14, uintptr(mute), 0)
		}
	})
}

// ---------- brightness ----------

var (
	brightMu   sync.Mutex
	brightBusy bool
	brightWant = -1
	brightLast = -1
)

func getBrightness() int {
	brightMu.Lock()
	if brightLast >= 0 {
		v := brightLast
		brightMu.Unlock()
		return v
	}
	brightMu.Unlock()
	out, err := powershell("(Get-CimInstance -Namespace root/WMI -ClassName WmiMonitorBrightness -ErrorAction Stop | Select-Object -First 1).CurrentBrightness")
	if err != nil {
		return -1
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return -1
	}
	brightMu.Lock()
	brightLast = v
	brightMu.Unlock()
	return v
}

func setBrightness(v int) {
	if v < 0 {
		v = 0
	}
	if v > 100 {
		v = 100
	}
	brightMu.Lock()
	brightWant = v
	brightLast = v
	if brightBusy {
		brightMu.Unlock()
		return
	}
	brightBusy = true
	brightMu.Unlock()
	go func() {
		for {
			brightMu.Lock()
			want := brightWant
			brightWant = -1
			if want < 0 {
				brightBusy = false
				brightMu.Unlock()
				return
			}
			brightMu.Unlock()
			powershell(fmt.Sprintf("Get-CimInstance -Namespace root/WMI -ClassName WmiMonitorBrightnessMethods | Invoke-CimMethod -MethodName WmiSetBrightness -Arguments @{Timeout=0;Brightness=%d} | Out-Null", want))
		}
	}()
}

// ---------- keyboard language ----------

var pGetLocaleInfoW = kernel32.NewProc("GetLocaleInfoW")

func keyboardLang() string {
	h := lastApp.Load()
	var tid uintptr
	if h != 0 {
		tid, _, _ = pGetWindowThreadProcessId.Call(h, 0)
	}
	hkl, _, _ := pGetKeyboardLayout.Call(tid)
	lang := hkl & 0xffff
	buf := make([]uint16, 16)
	pGetLocaleInfoW.Call(lang, 0x59, uintptr(unsafe.Pointer(&buf[0])), 16) // LOCALE_SISO639LANGNAME
	return strings.ToUpper(syscall.UTF16ToString(buf))
}

func nextKeyboardLang() {
	h := lastApp.Load()
	if h == 0 {
		return
	}
	pPostMessageW.Call(h, 0x0050, 0, 0x0001) // WM_INPUTLANGCHANGEREQUEST, HKL_NEXT
}

// ---------- system info ----------

type SysInfo struct {
	Computer string  `json:"computer"`
	Model    string  `json:"model"`
	CPU      string  `json:"cpu"`
	RAM      float64 `json:"ramGB"`
	RAMUsed  int     `json:"ramUsed"`
	OS       string  `json:"os"`
	Version  string  `json:"version"`
	Build    string  `json:"build"`
	DiskFree float64 `json:"diskFreeGB"`
	DiskSize float64 `json:"diskSizeGB"`
	Uptime   int64   `json:"uptimeMin"`
	User     string  `json:"user"`
	GPU      string  `json:"gpu"`
}

var gpuName string
var gpuOnce sync.Once

func regStr(root registry.Key, path, name string) string {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	s, _, _ := k.GetStringValue(name)
	return strings.TrimSpace(s)
}

func sysInfo() SysInfo {
	var s SysInfo
	s.Computer, _ = os.Hostname()
	s.User = os.Getenv("USERNAME")
	man := regStr(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\BIOS`, "SystemManufacturer")
	prod := regStr(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\BIOS`, "SystemProductName")
	s.Model = strings.TrimSpace(strings.TrimSuffix(man, " Inc.") + " " + prod)
	s.CPU = regStr(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "ProcessorNameString")
	var ms struct {
		Len, Load                  uint32
		Total, Avail, TPage, APage uint64
		TVirt, AVirt, AExt         uint64
	}
	ms.Len = uint32(unsafe.Sizeof(ms))
	pGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms)))
	s.RAM = math.Round(float64(ms.Total)/(1<<30)*10) / 10
	s.RAMUsed = int(ms.Load)
	cv := `SOFTWARE\Microsoft\Windows NT\CurrentVersion`
	s.OS = regStr(registry.LOCAL_MACHINE, cv, "ProductName")
	if build >= 22000 {
		s.OS = strings.Replace(s.OS, "Windows 10", "Windows 11", 1)
	}
	s.Version = regStr(registry.LOCAL_MACHINE, cv, "DisplayVersion")
	s.Build = regStr(registry.LOCAL_MACHINE, cv, "CurrentBuild")
	var free, total, tfree uint64
	pGetDiskFreeSpaceExW.Call(u16p(os.Getenv("SystemDrive")+`\`), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&tfree)))
	s.DiskFree = math.Round(float64(free)/1e9*10) / 10
	s.DiskSize = math.Round(float64(total)/1e9*10) / 10
	t, _, _ := pGetTickCount64.Call()
	s.Uptime = int64(t / 60000)
	gpuOnce.Do(func() {
		if out, err := powershell("(Get-CimInstance Win32_VideoController | Select-Object -ExpandProperty Name) -join ', '"); err == nil {
			gpuName = strings.TrimSpace(string(out))
		}
	})
	s.GPU = gpuName
	return s
}

// ---------- power ----------

func powerAction(what string) {
	switch what {
	case "lock":
		pLockWorkStation.Call()
	case "sleep":
		powershell("Add-Type -AssemblyName System.Windows.Forms;[System.Windows.Forms.Application]::SetSuspendState('Suspend',$false,$false)")
	case "restart":
		restoreShell()
		hiddenCmd("shutdown.exe", "/r", "/t", "0").Start()
	case "shutdown":
		restoreShell()
		hiddenCmd("shutdown.exe", "/s", "/t", "0").Start()
	case "logout":
		restoreShell()
		hiddenCmd("shutdown.exe", "/l").Start()
	}
}

// ---------- wallpaper ----------

func currentWallpaper() string {
	buf := make([]uint16, 1024)
	pSystemParametersInfoW.Call(spiGetDeskWallpaper, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])), 0)
	return syscall.UTF16ToString(buf)
}

func setWallpaper(path string) bool {
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\Desktop`, registry.SET_VALUE); err == nil {
		k.SetStringValue("WallpaperStyle", "10") // fill
		k.SetStringValue("TileWallpaper", "0")
		k.Close()
	}
	r, _, _ := pSystemParametersInfoW.Call(spiSetDeskWallpaper, 0, u16p(path), spifUpdateIniFile|spifSendChange)
	if r != 0 {
		go func() {
			time.Sleep(300 * time.Millisecond)
			checkWallpaper()
		}()
	}
	return r != 0
}

// ---------- recycle bin ----------

func trashInfo() (items int64, size int64) {
	var q struct {
		Size  uint32
		_     uint32
		Bytes int64
		Items int64
	}
	q.Size = uint32(unsafe.Sizeof(q))
	pSHQueryRecycleBinW.Call(0, uintptr(unsafe.Pointer(&q)))
	return q.Items, q.Bytes
}

func emptyTrash() {
	pSHEmptyRecycleBinW.Call(0, 0, 0)
}

// ---------- file open dialog ----------

func pickFile(filter string) string {
	type ofn struct {
		Size          uint32
		Owner         uintptr
		Instance      uintptr
		Filter        *uint16
		CustomFilter  *uint16
		MaxCustFilter uint32
		FilterIndex   uint32
		File          *uint16
		MaxFile       uint32
		FileTitle     *uint16
		MaxFileTitle  uint32
		InitialDir    *uint16
		Title         *uint16
		Flags         uint32
		FileOffset    uint16
		FileExtension uint16
		DefExt        *uint16
		CustData      uintptr
		Hook          uintptr
		TemplateName  *uint16
		Reserved      uintptr
		Reserved2     uint32
		FlagsEx       uint32
	}
	buf := make([]uint16, 1024)
	f := strings.ReplaceAll(filter, "|", "\x00") + "\x00\x00"
	fu := syscall.StringToUTF16(f)
	o := ofn{Filter: &fu[0], File: &buf[0], MaxFile: uint32(len(buf)), Flags: 0x00001000 | 0x00000800 | 0x00080000} // FILEMUSTEXIST|PATHMUSTEXIST|EXPLORER
	o.Size = uint32(unsafe.Sizeof(o))
	if r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&o))); r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
