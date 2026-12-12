package main

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	ole32    = windows.NewLazySystemDLL("ole32.dll")
	ntdll    = windows.NewLazySystemDLL("ntdll.dll")
	versionD = windows.NewLazySystemDLL("version.dll")
	comdlg32 = windows.NewLazySystemDLL("comdlg32.dll")
	powrprof = windows.NewLazySystemDLL("powrprof.dll")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pPostMessageW                  = user32.NewProc("PostMessageW")
	pSendMessageW                  = user32.NewProc("SendMessageW")
	pSendMessageTimeoutW           = user32.NewProc("SendMessageTimeoutW")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pDestroyWindow                 = user32.NewProc("DestroyWindow")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pGetWindowRect                 = user32.NewProc("GetWindowRect")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	pGetCursorPos                  = user32.NewProc("GetCursorPos")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pLoadIconW                     = user32.NewProc("LoadIconW")
	pSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	pGetForegroundWindow           = user32.NewProc("GetForegroundWindow")
	pBringWindowToTop              = user32.NewProc("BringWindowToTop")
	pIsIconic                      = user32.NewProc("IsIconic")
	pIsZoomed                      = user32.NewProc("IsZoomed")
	pIsWindowVisible               = user32.NewProc("IsWindowVisible")
	pIsWindow                      = user32.NewProc("IsWindow")
	pEnumWindows                   = user32.NewProc("EnumWindows")
	pEnumChildWindows              = user32.NewProc("EnumChildWindows")
	pGetWindowTextW                = user32.NewProc("GetWindowTextW")
	pSetWindowTextW                = user32.NewProc("SetWindowTextW")
	pGetWindowTextLengthW          = user32.NewProc("GetWindowTextLengthW")
	pGetClassNameW                 = user32.NewProc("GetClassNameW")
	pGetWindowLongPtrW             = user32.NewProc("GetWindowLongPtrW")
	pGetWindow                     = user32.NewProc("GetWindow")
	pGetWindowThreadProcessId      = user32.NewProc("GetWindowThreadProcessId")
	pFindWindowW                   = user32.NewProc("FindWindowW")
	pFindWindowExW                 = user32.NewProc("FindWindowExW")
	pReleaseCapture                = user32.NewProc("ReleaseCapture")
	pSetWindowRgn                  = user32.NewProc("SetWindowRgn")
	pRegisterHotKey                = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey              = user32.NewProc("UnregisterHotKey")
	pSystemParametersInfoW         = user32.NewProc("SystemParametersInfoW")
	pGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	pGetDpiForSystem               = user32.NewProc("GetDpiForSystem")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pSetWindowCompositionAttribute = user32.NewProc("SetWindowCompositionAttribute")
	pSendInput                     = user32.NewProc("SendInput")
	pKeybdEvent                    = user32.NewProc("keybd_event")
	pAttachThreadInput             = user32.NewProc("AttachThreadInput")
	pGetKeyboardLayout             = user32.NewProc("GetKeyboardLayout")
	pLockWorkStation               = user32.NewProc("LockWorkStation")
	pExitWindowsEx                 = user32.NewProc("ExitWindowsEx")
	pMonitorFromWindow             = user32.NewProc("MonitorFromWindow")
	pMonitorFromPoint              = user32.NewProc("MonitorFromPoint")
	pGetMonitorInfoW               = user32.NewProc("GetMonitorInfoW")
	pGetIconInfo                   = user32.NewProc("GetIconInfo")
	pDestroyIcon                   = user32.NewProc("DestroyIcon")
	pGetDC                         = user32.NewProc("GetDC")
	pReleaseDC                     = user32.NewProc("ReleaseDC")
	pAllowSetForegroundWindow      = user32.NewProc("AllowSetForegroundWindow")
	pGetShellWindow                = user32.NewProc("GetShellWindow")
	pSetTimer                      = user32.NewProc("SetTimer")
	pKillTimer                     = user32.NewProc("KillTimer")
	pGetAncestor                   = user32.NewProc("GetAncestor")
	pGetLastActivePopup            = user32.NewProc("GetLastActivePopup")

	pCreateRoundRectRgn = gdi32.NewProc("CreateRoundRectRgn")
	pCreateRectRgn      = gdi32.NewProc("CreateRectRgn")
	pCombineRgn         = gdi32.NewProc("CombineRgn")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pGetDIBits          = gdi32.NewProc("GetDIBits")
	pGetObjectW         = gdi32.NewProc("GetObjectW")
	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")

	pGetModuleHandleW           = kernel32.NewProc("GetModuleHandleW")
	pCreateMutexW               = kernel32.NewProc("CreateMutexW")
	pGetSystemPowerStatus       = kernel32.NewProc("GetSystemPowerStatus")
	pGlobalMemoryStatusEx       = kernel32.NewProc("GlobalMemoryStatusEx")
	pGetTickCount64             = kernel32.NewProc("GetTickCount64")
	pQueryFullProcessImageNameW = kernel32.NewProc("QueryFullProcessImageNameW")
	pGetDiskFreeSpaceExW        = kernel32.NewProc("GetDiskFreeSpaceExW")
	pGetVolumeInformationW      = kernel32.NewProc("GetVolumeInformationW")
	pGetLogicalDrives           = kernel32.NewProc("GetLogicalDrives")
	pGetDriveTypeW              = kernel32.NewProc("GetDriveTypeW")
	pGetCurrentThreadId         = kernel32.NewProc("GetCurrentThreadId")

	pShellExecuteW               = shell32.NewProc("ShellExecuteW")
	pShellExecuteExW             = shell32.NewProc("ShellExecuteExW")
	pSHGetFileInfoW              = shell32.NewProc("SHGetFileInfoW")
	pSHGetImageList              = shell32.NewProc("SHGetImageList")
	pSHParseDisplayName          = shell32.NewProc("SHParseDisplayName")
	pSHFileOperationW            = shell32.NewProc("SHFileOperationW")
	pSHGetKnownFolderPath        = shell32.NewProc("SHGetKnownFolderPath")
	pSHQueryRecycleBinW          = shell32.NewProc("SHQueryRecycleBinW")
	pSHEmptyRecycleBinW          = shell32.NewProc("SHEmptyRecycleBinW")
	pSHQueryUserNotificationSt   = shell32.NewProc("SHQueryUserNotificationState")
	pSHGetPropertyStoreForWindow = shell32.NewProc("SHGetPropertyStoreForWindow")

	pDwmExtendFrameIntoClientArea = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
	pDwmSetWindowAttribute        = dwmapi.NewProc("DwmSetWindowAttribute")
	pDwmGetWindowAttribute        = dwmapi.NewProc("DwmGetWindowAttribute")

	pCoInitializeEx = ole32.NewProc("CoInitializeEx")
	pOleInitialize  = ole32.NewProc("OleInitialize")
	pCoTaskMemFree  = ole32.NewProc("CoTaskMemFree")
	pCoCreateInst   = ole32.NewProc("CoCreateInstance")
	pPropVariantClr = ole32.NewProc("PropVariantClear")

	pRtlGetVersion = ntdll.NewProc("RtlGetVersion")

	pGetFileVersionInfoSizeW = versionD.NewProc("GetFileVersionInfoSizeW")
	pGetFileVersionInfoW     = versionD.NewProc("GetFileVersionInfoW")
	pVerQueryValueW          = versionD.NewProc("VerQueryValueW")

	pGetOpenFileNameW = comdlg32.NewProc("GetOpenFileNameW")
	pSetSuspendState  = powrprof.NewProc("SetSuspendState")
)

const (
	wsPopup            = 0x80000000
	wsCaption          = 0x00C00000
	wsSysMenu          = 0x00080000
	wsThickFrame       = 0x00040000
	wsMinimizeBox      = 0x00020000
	wsMaximizeBox      = 0x00010000
	wsClipChildren     = 0x02000000
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000

	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	wsExAppWindow  = 0x00040000
	wsExNoActivate = 0x08000000
	wsExLayered    = 0x00080000

	wmCreate           = 0x0001
	wmDestroy          = 0x0002
	wmSize             = 0x0005
	wmActivate         = 0x0006
	wmSetFocus         = 0x0007
	wmClose            = 0x0010
	wmEraseBkgnd       = 0x0014
	wmSettingChange    = 0x001A
	wmGetMinMaxInfo    = 0x0024
	wmMouseActivate    = 0x0021
	wmNcCalcSize       = 0x0083
	wmNcHitTest        = 0x0084
	wmNcActivate       = 0x0086
	wmNcLButtonDown    = 0x00A1
	wmSysCommand       = 0x0112
	wmTimer            = 0x0113
	wmMove             = 0x0003
	wmMoving           = 0x0216
	wmDisplayChange    = 0x007E
	wmHotkey           = 0x0312
	wmDpiChanged       = 0x02E0
	wmPowerBroadcast   = 0x0218
	wmEndSession       = 0x0016
	wmQueryEndSession  = 0x0011
	wmApp              = 0x8000
	wmAppRun           = wmApp + 1
	wmWindowPosChanged = 0x0047

	swHide            = 0
	swShowNormal      = 1
	swShowMinimized   = 2
	swMaximize        = 3
	swShowNoActivate  = 4
	swShow            = 5
	swMinimize        = 6
	swShowMinNoActive = 7
	swShowNA          = 8
	swRestore         = 9

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020
	swpShowWindow   = 0x0040
	swpHideWindow   = 0x0080

	htCaption     = 2
	htLeft        = 10
	htRight       = 11
	htTop         = 12
	htTopLeft     = 13
	htTopRight    = 14
	htBottom      = 15
	htBottomLeft  = 16
	htBottomRight = 17

	scMinimize = 0xF020
	scMaximize = 0xF030
	scRestore  = 0xF120
	scClose    = 0xF060

	gwlStyle   = -16
	gwlExStyle = -20
	gwOwner    = 4

	smCxScreen       = 0
	smCyScreen       = 1
	smCxFrame        = 32
	smCyFrame        = 33
	smCxPaddedBorder = 92

	spiGetWorkArea      = 0x0030
	spiSetWorkArea      = 0x002F
	spiGetDeskWallpaper = 0x0073
	spiSetDeskWallpaper = 0x0014
	spifUpdateIniFile   = 0x01
	spifSendChange      = 0x02

	modAlt      = 0x0001
	modControl  = 0x0002
	modShift    = 0x0004
	modWin      = 0x0008
	modNoRepeat = 0x4000

	idcArrow = 32512
)

var hwndTopmost = ^uintptr(0)   // -1
var hwndNoTopmost = ^uintptr(1) // -2

type POINT struct{ X, Y int32 }

type RECT struct{ Left, Top, Right, Bottom int32 }

func (r RECT) W() int32 { return r.Right - r.Left }
func (r RECT) H() int32 { return r.Bottom - r.Top }

type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
	Private uint32
}

type WNDCLASSEX struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type MARGINS struct{ Left, Right, Top, Bottom int32 }

type MINMAXINFO struct {
	Reserved     POINT
	MaxSize      POINT
	MaxPosition  POINT
	MinTrackSize POINT
	MaxTrackSize POINT
}

type NCCALCSIZE_PARAMS struct {
	Rgrc  [3]RECT
	Lppos uintptr
}

type MONITORINFO struct {
	Size    uint32
	Monitor RECT
	Work    RECT
	Flags   uint32
}

type GUID struct {
	D1 uint32
	D2 uint16
	D3 uint16
	D4 [8]byte
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func u16p(s string) uintptr { return uintptr(unsafe.Pointer(u16(s))) }

func lo16(v uintptr) int32 { return int32(int16(v & 0xffff)) }
func hi16(v uintptr) int32 { return int32(int16((v >> 16) & 0xffff)) }

func comCall(obj uintptr, idx int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

func comRelease(obj uintptr) {
	if obj != 0 {
		comCall(obj, 2)
	}
}

func readWString(p uintptr) string {
	if p == 0 {
		return ""
	}
	n := 0
	for *(*uint16)(unsafe.Pointer(p + uintptr(n)*2)) != 0 && n < 32768 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(p)), n))
}

func windowText(h uintptr) string {
	n, _, _ := pGetWindowTextLengthW.Call(h)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func className(h uintptr) string {
	buf := make([]uint16, 256)
	pGetClassNameW.Call(h, uintptr(unsafe.Pointer(&buf[0])), 256)
	return syscall.UTF16ToString(buf)
}

func windowRect(h uintptr) RECT {
	var r RECT
	pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return r
}

func cursorPos() POINT {
	var p POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p
}

// winBuild returns the Windows build number (22000+ = Windows 11).
func winBuild() uint32 {
	type osvi struct {
		Size, Major, Minor, Build, Platform uint32
		CSD                                 [128]uint16
	}
	var v osvi
	v.Size = uint32(unsafe.Sizeof(v))
	pRtlGetVersion.Call(uintptr(unsafe.Pointer(&v)))
	return v.Build
}

func shellOpen(target, args string) bool {
	var a uintptr
	if args != "" {
		a = u16p(args)
	}
	r, _, _ := pShellExecuteW.Call(0, u16p("open"), u16p(target), a, 0, swShowNormal)
	return r > 32
}

func shellVerb(verb, target string) bool {
	// SHELLEXECUTEINFOW with SEE_MASK_INVOKEIDLIST so verbs like "properties" work.
	type sei struct {
		Size      uint32
		Mask      uint32
		Hwnd      uintptr
		Verb      *uint16
		File      *uint16
		Params    *uint16
		Dir       *uint16
		Show      int32
		InstApp   uintptr
		IDList    uintptr
		Class     *uint16
		KeyClass  uintptr
		HotKey    uint32
		IconOrMon uintptr
		Process   uintptr
	}
	s := sei{Mask: 0x0000000C, Verb: u16(verb), File: u16(target), Show: swShowNormal}
	s.Size = uint32(unsafe.Sizeof(s))
	r, _, _ := pShellExecuteExW.Call(uintptr(unsafe.Pointer(&s)))
	return r != 0
}

func coInitSTA() {
	pCoInitializeEx.Call(0, 0x2|0x4) // APARTMENTTHREADED | DISABLE_OLE1DDE
}
