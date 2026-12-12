// Amber in English: the pages are written in Lithuanian, and this file swaps the
// visible texts (text, title, placeholder) for English while the language is "en".
// Switching back to Lithuanian restores the original texts.
'use strict';

const EN = {
  // menu bar and the amber drop menu
  'Failai': 'Files', 'Apie šį kompiuterį': 'About This Computer', 'Nustatymai…': 'Settings…', 'Programos': 'Apps',
  'Windows nustatymai…': 'Windows Settings…', 'Priverstinai uždaryti…': 'Force Quit…', 'Užmigdyti': 'Sleep',
  'Paleisti iš naujo…': 'Restart…', 'Išjungti…': 'Shut Down…', 'Užrakinti ekraną': 'Lock Screen', 'Išeiti iš Amber': 'Quit Amber',
  'Slėpti kitus': 'Hide Others', 'Rodyti visus': 'Show All', 'Naujas langas': 'New Window', 'Naujas aplankas': 'New Folder',
  'Atidaryti': 'Open', 'Uždaryti langą': 'Close Window', 'Perkelti į šiukšlinę': 'Move to Trash', 'Naujas': 'New',
  'Nauja kortelė': 'New Tab', 'Atidaryti…': 'Open…', 'Išsaugoti': 'Save', 'Išsaugoti kaip…': 'Save As…', 'Spausdinti…': 'Print…',
  'Atšaukti': 'Cancel', 'Iškirpti': 'Cut', 'Kopijuoti': 'Copy', 'Įklijuoti': 'Paste', 'Pažymėti viską': 'Select All', 'Rasti…': 'Find…',
  'Iškarpinės istorija': 'Clipboard History', 'Jaustukai ir simboliai': 'Emoji & Symbols', 'Sumažinti': 'Minimize',
  'Tikras dydis': 'Actual Size', 'Visas ekranas': 'Full Screen', 'Darbalaukis': 'Desktop', 'Atsisiuntimai': 'Downloads',
  'Dokumentai': 'Documents', 'Paveikslėliai': 'Pictures', 'Pagrindinis aplankas': 'Home', 'Šiukšlinė': 'Trash',
  'Padidinti / atkurti': 'Zoom / Restore', 'Prilipdyti kairėje': 'Snap Left', 'Prilipdyti dešinėje': 'Snap Right',
  'Užduočių rodinys': 'Task View', 'Rodyti darbalaukį': 'Show Desktop', 'Programos pagalba': 'App Help',
  'Kaip naudotis Amber': 'How to Use Amber', 'Ar tikrai norite paleisti kompiuterį iš naujo?': 'Are you sure you want to restart the computer?',
  'Paleisti iš naujo': 'Restart', 'Ar tikrai norite išjungti kompiuterį?': 'Are you sure you want to shut down the computer?',
  'Išjungti': 'Shut Down', 'Ar tikrai norite atsijungti?': 'Are you sure you want to log out?', 'Atsijungti': 'Log Out',
  'Neišsaugoti darbai programose gali būti prarasti.': 'Unsaved work in apps may be lost.', 'Išeiti iš Amber?': 'Quit Amber?',
  'Windows užduočių juosta bus vėl parodyta. Amber galėsite paleisti iš naujo bet kada.': 'The Windows taskbar will be shown again. You can start Amber again any time.',
  'Išeiti': 'Quit', 'Taisyti': 'Edit', 'Rodinys': 'View', 'Langas': 'Window', 'Pagalba': 'Help', 'Failas': 'File',
  'Slėpti Windows užduočių juostą': 'Hide the Windows taskbar', 'Rodyti Windows užduočių juostą (sistemos dėklas)': 'Show the Windows taskbar (system tray)',
  'Klaviatūros kalba (spustelėkite, kad pakeistumėte)': 'Keyboard language (click to change)', 'Valdymo centras': 'Control Centre',
  'Baterija': 'Battery', 'Maitinimo adapteris': 'Power adapter', 'Įjungtas energijos taupymas': 'Battery saver is on',
  'Rodyti procentus': 'Show percentage', 'Energijos taupymas…': 'Battery Saver…', 'Maitinimo nustatymai…': 'Power Settings…',
  'Nėra adapterio': 'No adapter', 'Ieškoma tinklų…': 'Looking for networks…', 'Kiti tinklai (Windows)…': 'Other Networks (Windows)…',
  'Wi‑Fi nustatymai…': 'Wi‑Fi Settings…', 'Žinomi tinklai': 'Known networks', 'Kiti tinklai': 'Other networks', 'Tinklų nerasta': 'No networks found',
  'Wi‑Fi adapteris nerastas': 'No Wi‑Fi adapter found', 'Garsas': 'Sound', 'Garso nustatymai…': 'Sound Settings…',
  'Laidinis tinklas': 'Wired network', 'Įrenginiai': 'Devices', 'Antras ekranas': 'Second screen', 'Tamsus režimas': 'Dark Mode',
  'Įjungtas': 'On', 'Išjungtas': 'Off', 'Pranešimai': 'Notifications', 'Ekranas': 'Display', 'Skaitoma…': 'Reading…',
  'Šio ekrano šviesumo valdyti negalima': 'The brightness of this screen can’t be changed', 'Ekrano nuotrauka': 'Screenshot',
  'Iškarpinė': 'Clipboard', 'Užrakinti': 'Lock', 'Nustatymai': 'Settings', 'Neprisijungta': 'Not connected',
  // dock
  'Pašalinti': 'Remove', 'Ištuštinti šiukšlinę': 'Empty Trash', 'Naujas Failų langas': 'New Files Window', 'Laikyti doke': 'Keep in Dock',
  'Rodyti Explorer’yje': 'Show in Explorer', 'Uždaryti visus langus': 'Close All Windows', 'Uždaryti': 'Close', 'Gerai': 'OK',
  // files
  'Atgal (Alt+←)': 'Back (Alt+←)', 'Pirmyn (Alt+→)': 'Forward (Alt+→)', 'Piktogramos (Ctrl+1)': 'Icons (Ctrl+1)', 'Sąrašas (Ctrl+2)': 'List (Ctrl+2)',
  'Rūšiuoti': 'Sort', 'Naujas aplankas (Ctrl+Shift+N)': 'New Folder (Ctrl+Shift+N)', 'Ieškoti': 'Search', 'Rūšiuoti pagal': 'Sort by',
  'Pavadinimą': 'Name', 'Pavadinimas': 'Name', 'Tipą': 'Kind', 'Tipas': 'Kind', 'Keitimo datą': 'Date Modified', 'Dydį': 'Size', 'Dydis': 'Size',
  'Didėjančiai': 'Ascending', 'Mažėjančiai': 'Descending', 'Šis kompiuteris': 'This Computer', 'Mėgstamiausi': 'Favourites',
  'Nieko nerasta': 'Nothing found', 'Aplankas tuščias': 'This folder is empty', 'Keitimo data': 'Date Modified',
  'Atidaryti naujame lange': 'Open in New Window', 'Atidaryti su…': 'Open With…', 'Peržiūra': 'Quick Look', 'Pervadinti': 'Rename',
  'Įklijuoti į aplanką': 'Paste into Folder', 'Kopijuoti kelią': 'Copy Path', 'Ypatybės': 'Properties',
  'Naujas tekstinis dokumentas': 'New Text Document', 'Sąrašas': 'List', 'Piktogramos': 'Icons', 'Rodyti paslėptus failus': 'Show Hidden Files',
  'Atidaryti terminale': 'Open in Terminal', 'Atidaryti Explorer’yje': 'Open in Explorer', 'Aplanko ypatybės': 'Folder Properties',
  'Nepavyko perkelti': 'Couldn’t move', 'Kelias nukopijuotas': 'Path copied', 'Nepavyko pervadinti': 'Couldn’t rename',
  '(tuščias failas)': '(empty file)', 'Muzika': 'Music', 'Vaizdo įrašai': 'Videos', 'Naujas aplankas ': 'New Folder ',
  // launchpad and search
  'Programų sąrašas ruošiamas…': 'Preparing the app list…', 'Skaičiuotuvas': 'Calculator', 'Geriausias atitikmuo': 'Top Hit',
  'Žaidimai': 'Games', 'Veiksmai': 'Actions', 'Aplankai': 'Folders', 'Internete': 'Web', 'Vykdyti': 'Run', 'Nustatymai ir valdymas': 'Settings', 'Failai ir aplankai': 'Files and Folders', 'Internetas': 'Web',
  // settings: sidebar
  'Išvaizda': 'Appearance', 'Darbalaukis ir dokas': 'Desktop & Dock', 'Ekrano užsklanda': 'Wallpaper', 'Meniu juosta': 'Menu Bar',
  'Klaviatūra ir paieška': 'Keyboard & Search', 'Bendrieji': 'General', 'Windows nustatymai': 'Windows Settings', 'Amber apvalkalas': 'Amber shell',
  'Sveiki atvykę į Amber': 'Welcome to Amber', 'Jūsų Windows dabar atrodo ir veikia kaip Mac, bet tai tik jūsų Amber. 🙂': 'Your Windows now looks and works like a Mac, but it’s all your own Amber. 🙂',
  'Paieška': 'Search', 'Dokas': 'Dock', 'Spustelėkite programą, kad atidarytumėte. Tempkite piktogramas, kad pakeistumėte tvarką, arba ištempkite aukštyn, kad pašalintumėte.':
    'Click an app to open it. Drag icons to reorder them, or drag one up and out to remove it.',
  'Doke esanti „Programos“ piktograma parodo visas kompiuterio programas, kaip Launchpad.': 'The “Apps” icon in the Dock shows every app on the computer, like Launchpad.',
  'Viršutinės juostos dešinėje: Wi‑Fi, garsas, šviesumas, tamsus režimas ir kalendorius.': 'On the right of the menu bar: Wi‑Fi, sound, brightness, dark mode and the calendar.',
  'Windows užduočių juosta': 'Windows taskbar', 'Pasirinkti ekrano užsklandą': 'Choose a wallpaper', 'Pradėti': 'Get Started',
  'Tema taikoma Amber ir, pasirinkus šviesią ar tamsią, visam Windows.': 'The theme applies to Amber and, if you pick light or dark, to all of Windows.',
  'Automatinė': 'Auto', 'Šviesi': 'Light', 'Tamsi': 'Dark', 'Mėlyna': 'Blue', 'Violetinė': 'Purple', 'Rožinė': 'Pink', 'Žalia': 'Green',
  'Gintarinė': 'Amber', 'Raudona': 'Red', 'Grafito': 'Graphite', 'Akcento spalva': 'Accent colour', 'Mygtukai, pažymėjimai ir jungikliai': 'Buttons, selections and switches',
  'Permatomumas': 'Transparency', 'Meniu juosta ir dokas rodo išblukintą ekrano užsklandą': 'The menu bar and Dock show a blurred wallpaper',
  'Dydis': 'Size', 'Mažas': 'Small', 'Didelis': 'Large', 'Didinimas': 'Magnification', 'Piktogramos padidėja užvedus pelę': 'Icons grow when you point at them',
  'Didinimo dydis': 'Magnification size', 'Mažiau': 'Less', 'Daugiau': 'More', 'Automatiškai slėpti ir rodyti doką': 'Automatically hide and show the Dock',
  'Dokas pasirodys, kai pelę nuvesite į ekrano apačią': 'The Dock appears when you move the pointer to the bottom of the screen',
  'Rodyti atidarytas, bet neprisegtas programas': 'Show open apps that aren’t kept in the Dock', 'Slėpti Windows užduočių juostą ': 'Hide the Windows taskbar ',
  'Kol veikia Amber. Išjungus dokas bus rodomas virš užduočių juostos.': 'While Amber is running. When off, the Dock sits above the taskbar.',
  'Pašalinti iš doko': 'Remove from Dock', 'Prisegtos programos': 'Apps in the Dock', 'Tvarką keiskite tempdami piktogramas pačiame doke.': 'Reorder them by dragging the icons in the Dock itself.',
  'Pridėti programą…': 'Add an App…', 'Pridėti': 'Add', 'Ieškoti programos': 'Search for an app', 'Pridėti į doką': 'Add to Dock',
  'Rodyti datą': 'Show the date', 'Rodyti sekundes': 'Show seconds', 'Rodyti baterijos procentus': 'Show battery percentage',
  'Rodyti klaviatūros kalbą': 'Show the keyboard language', 'Spustelėjus kalba pakeičiama': 'Click it to switch language', 'Laikrodis': 'Clock',
  'Dabartinė užsklanda': 'Current wallpaper', 'Vientisa spalva': 'Solid colour', 'Pasirinkti nuotrauką…': 'Choose a Photo…', 'Nepavyko pakeisti': 'Couldn’t change it',
  'Kuriama užsklanda…': 'Creating the wallpaper…', 'Mūsų pačių sukurtos užsklandos.': 'Wallpapers made by us.', 'Amber užsklandos': 'Amber wallpapers',
  'Garso įrenginys nerastas': 'No sound device found', 'Išvestis': 'Output', 'Įrenginys': 'Device', 'Garsumas': 'Volume',
  'Kiti garso nustatymai': 'More sound settings', 'Įrenginių pasirinkimas, mikrofonas, garso efektai': 'Choosing devices, microphone, sound effects',
  'Šviesumas': 'Brightness', 'Šio ekrano šviesumo Windows valdyti neleidžia': 'Windows doesn’t allow changing this screen’s brightness',
  'Naktinė šviesa': 'Night Light', 'Šiltesnės spalvos vakare': 'Warmer colours in the evening', 'Nustatyti…': 'Set Up…',
  'Raiška, mastelis ir keli ekranai': 'Resolution, scale and multiple displays', 'Naudojamas laidinis tinklas': 'Using a wired network',
  'Pasirinkite tinklą žemiau': 'Choose a network below', 'Žinomas tinklas': 'Known network', 'Naujas tinklas': 'New network',
  ' · apsaugotas': ' · secured', ' · atviras': ' · open', 'Jungiamasi…': 'Connecting…', 'Prisijungti': 'Join', 'Pamiršti': 'Forget',
  'Prie naujo apsaugoto tinklo jungsitės per Windows langą (reikia slaptažodžio).': 'You’ll join a new secured network in a Windows window (a password is needed).',
  'Daugiau Wi‑Fi nustatymų': 'More Wi‑Fi settings', 'Ausinių, pelių ir kitų įrenginių prijungimas vyksta per Windows.': 'Headphones, mice and other devices are connected through Windows.',
  'Bluetooth įrenginiai': 'Bluetooth devices', 'Pridėti naują įrenginį': 'Add a new device', 'Pridėti…': 'Add…',
  'Šis kompiuteris neturi baterijos': 'This computer has no battery', 'Maitinamas iš elektros tinklo': 'Powered from the mains',
  'Prijungta prie maitinimo': 'Plugged in', 'Naudojama baterija': 'On battery', 'Energijos taupymas': 'Battery saver', 'Kraunama': 'Charging',
  'Maitinimas ir miegas': 'Power & sleep', 'Kada išsijungia ekranas ir užmiega kompiuteris': 'When the screen turns off and the computer sleeps',
  'Paieškos spartusis klavišas': 'Search shortcut', 'Alt + Tarpas': 'Alt + Space', 'Ctrl + Tarpas': 'Ctrl + Space', 'Ctrl + Alt + Tarpas': 'Ctrl + Alt + Space',
  'Programų (Launchpad) klavišas': 'Apps (Launchpad) shortcut', 'Nėra': 'None', 'Interneto paieška': 'Web search', 'Klaviatūra': 'Keyboard',
  'Kalbos ir klaviatūros išdėstymai': 'Languages and keyboard layouts', 'Programų sąrašas': 'App list',
  'Jei nauja programa nerodoma Programose ar Paieškoje': 'If a new app doesn’t show in Apps or Search', 'Atnaujinti': 'Refresh', 'Atnaujinama…': 'Refreshing…',
  'Paleisti Amber kartu su Windows': 'Start Amber with Windows', 'Islet (Dynamic Island)': 'Islet (Dynamic Island)',
  'Amber meniu juostos viduryje yra vietos jūsų Islet salelei. Amber ieško Islet.exe šalia Amber.exe, Atsisiuntimuose, Darbalaukyje ir Dokumentuose.':
    'The middle of Amber’s menu bar has room for your Islet. Amber looks for Islet.exe next to Amber.exe and in Downloads, Desktop and Documents.',
  'Paleisti Islet kartu su Amber': 'Start Islet with Amber', 'Islet.exe dar nerastas': 'Islet.exe not found yet', 'Paleisti Islet dabar': 'Start Islet Now',
  'Islet paleistas': 'Islet started', 'Islet.exe nerastas. Įdėkite jį šalia Amber.exe': 'Islet.exe not found. Put it next to Amber.exe',
  'Pasisveikinimo langas': 'Welcome screen', 'Rodyti': 'Show', 'Windows užduočių juosta vėl bus parodyta': 'The Windows taskbar will be shown again',
  'Mac stiliaus apvalkalas Windows · versija 1.2': 'A Mac-style shell for Windows · version 1.2', 'Renkama informacija…': 'Gathering information…',
  'Procesorius': 'Processor', 'Atmintis (RAM)': 'Memory (RAM)', 'Vaizdo plokštė': 'Graphics', 'Veikia be perkrovimo': 'Uptime', 'Diskas C:': 'Disk C:',
  'Sistemos informacija': 'System Information', 'Windows informacija…': 'Windows Information…', 'Windows naujinimas': 'Windows Update',
  'Pelė ir planšetė': 'Mouse & Touchpad', 'Data ir laikas': 'Date & Time', 'Kalba ir regionas': 'Language & Region', 'Privatumas ir sauga': 'Privacy & Security',
  'Valdymo skydas': 'Control Panel', 'Užduočių tvarkytuvė': 'Task Manager', 'Šie nustatymai atsidaro Windows nustatymų programoje.': 'These settings open in the Windows Settings app.',
  'Spausdintuvai': 'Printers', 'Programos ir funkcijos': 'Apps & Features', 'Paskyros': 'Accounts', 'Pelė ir jutiklinė planšetė': 'Mouse & Touchpad',
  'Išjungti kompiuterį': 'Shut Down', 'Užrakinti kompiuterį': 'Lock', 'Kompiuteris': 'Computer',
  'Neturite teisės pasiekti šio aplanko': 'You don’t have permission to open this folder', 'Tokio aplanko nėra': 'That folder doesn’t exist',
  'Šiaurė': 'North', 'Rūkas': 'Fog', 'Kopos': 'Dunes', 'Aurora': 'Aurora', 'Gintaras': 'Amber', 'Jūra': 'Sea', 'Naktis': 'Night',
  'Eiti': 'Go', 'Vietos': 'Locations', 'Padidinti mastelį': 'Zoom In', 'Sumažinti mastelį': 'Zoom Out', 'Grafitas': 'Graphite', 'Paleisti': 'Start', 'Sistema': 'System', 'Saugykla': 'Storage',
  // new in 1.2 (updates)
  'Ieškoti atnaujinimų': 'Check for Updates', 'Atnaujinimai': 'Updates', 'Amber pats patikrina kartą per dieną': 'Amber checks by itself once a day',
  'Tikrinama…': 'Checking…', 'Nepavyko patikrinti atnaujinimų': 'Could not check for updates', 'Atnaujinti': 'Update',
  'Amber atsisiųs naują versiją ir pats paleis save iš naujo.': 'Amber downloads the new version and restarts by itself.',
  'Atsisiunčiama…': 'Downloading…', 'Amber paleidžiamas iš naujo…': 'Restarting Amber…',
  // new in 1.1
  'Aktyvūs kampai': 'Hot Corners', 'Nuveskite pelę į ekrano kampą ir trumpai palaikykite – įvyks pasirinktas veiksmas.': 'Move the pointer into a screen corner and hold it there briefly to run the chosen action.',
  'Viršuje kairėje': 'Top left', 'Viršuje dešinėje': 'Top right', 'Apačioje kairėje': 'Bottom left', 'Apačioje dešinėje': 'Bottom right',
  'Orai': 'Weather', 'Temperatūra meniu juostoje šalia laikrodžio. Spustelėkite ją – pamatysite 5 dienų prognozę. Duomenys: Open-Meteo.': 'The temperature in the menu bar next to the clock. Click it for a 5-day forecast. Data: Open-Meteo.',
  'Rodyti orus': 'Show the weather', 'Miestas': 'City', 'Ieškoti miesto': 'Search for a city',
  'Užsklanda keičiasi per dieną': 'Wallpaper changes through the day', 'Rytą rūkas, dieną Baltija, vakare gintaras, naktį – naktis': 'Fog in the morning, the Baltic by day, amber in the evening, night after dark',
  'Baltija': 'Baltic', 'Šiandien': 'Today', 'Rytoj': 'Tomorrow', 'Atnaujinta': 'Updated', 'Orų nustatymai…': 'Weather Settings…', 'Orai nepasiekiami': 'Weather unavailable',
  'Nutildyti': 'Mute',
  'Kalba': 'Language', 'Amber kalba': 'Amber language', 'Paleidimas': 'Startup', 'Lietuvių': 'Lietuvių', 'English': 'English', 'Pagal Windows': 'Same as Windows',
};

// Texts with a changing part: [regex on the Lithuanian text, English replacement]
const EN_RX = [
  [/^Atsijungti \((.*)\)…$/, 'Log Out $1…'],
  [/^Apie „(.+)“$/, 'About $1'],
  [/^Uždaryti „(.+)“$/, 'Quit $1'],
  [/^Paieška \((.+)\)$/, (m, k) => 'Search (' + k.replace('Tarpas', 'Space') + ')'],
  [/^Atsijungti nuo „(.+)“$/, 'Disconnect from “$1”'],
  [/^Energijos šaltinis: (.+)$/, (m, s) => 'Power source: ' + tr(s)],
  [/^Liko apie (\d+) val\. (\d+) min\.$/, 'About $1 h $2 min left'],
  [/^Išvestis: (.+)$/, 'Output: $1'],
  [/^Paieška: „(.+)“$/, 'Search: “$1”'],
  [/^(\d+) GB laisva$/, '$1 GB free'],
  [/^(.+) GB laisva iš (.+)$/, '$1 GB free of $2'],
  [/^(\d+) iš (\d+) pažymėta$/, '$1 of $2 selected'],
  [/^Iškirpta: (.+)$/, (m, s) => 'Cut: ' + tr(s)],
  [/^Nukopijuota: (.+)$/, (m, s) => 'Copied: ' + tr(s)],
  [/^Perkelta į šiukšlinę: (.+)$/, (m, s) => 'Moved to Trash: ' + tr(s)],
  [/^(\d+) (elementas|elementai|elementų)$/, (m, n) => n + (n === '1' ? ' item' : ' items')],
  [/^Prisijungta, signalas (\d+)%$/, 'Connected, signal $1%'],
  [/^(\d+)% naudojama$/, '$1% used'],
  [/^⚠ (.+) jau užimtas kitos programos\. Pasirinkite kitą\.$/, '⚠ $1 is already used by another app. Choose another.'],
  [/^Ieškoti internete: „(.+)“$/, 'Search the web for “$1”'],
  [/^Šiandien, (.+)$/, 'Today, $1'],
  [/^Orai: (.+)$/, 'Weather: $1'],
  [/^Atnaujinti Amber \((.+)\)…$/, 'Update Amber ($1)…'],
  [/^Turite naujausią Amber \((.+)\)$/, 'You have the newest Amber ($1)'],
  [/^Yra nauja Amber versija: (.+)$/, 'Amber $1 is available'],
  [/^Atnaujinti nepavyko: (.+)$/, 'Update failed: $1'],
  [/^Atnaujinta (.+)$/, 'Updated $1'],
  [/^Vakar, (.+)$/, 'Yesterday, $1'],
  [/^(.+) — Failai$/, '$1 — Files'],
  [/^(.+) — Nustatymai$/, '$1 — Settings'],
  [/^(\d+) d\. (\d+) val\.$/, '$1 d $2 h'],
  [/^(\d+) val\. (\d+) min\.$/, '$1 h $2 min'],
];

let LANG = 'lt';
function tr(s) {
  if (LANG !== 'en' || !s) return s;
  const t = s.trim();
  if (!t) return s;
  let out = EN[t];
  if (out === undefined) {
    for (const [rx, rep] of EN_RX) if (rx.test(t)) { out = t.replace(rx, rep); break; }
  }
  if (out === undefined) return s;
  return s.replace(t, out);
}

// ---- apply to the page ----
const ORIG = new WeakMap();      // text node → Lithuanian text
const ORIG_ATTR = new WeakMap(); // element → {attr: Lithuanian text}
const ATTRS = ['title', 'placeholder', 'aria-label'];
let applying = false;

function trNode(n) {
  if (n.nodeType === 3) {
    const p = n.parentNode;
    if (!p || p.nodeName === 'SCRIPT' || p.nodeName === 'STYLE' || (p.closest && p.closest('[data-noi18n],input,textarea'))) return;
    let o = ORIG.get(n);
    // the page changed this text itself: it is the new original
    if (o === undefined || (n.nodeValue !== o.lt && n.nodeValue !== o.en)) { o = { lt: n.nodeValue, en: null }; ORIG.set(n, o); }
    const want = LANG === 'en' ? (o.en = tr(o.lt)) : o.lt;
    if (n.nodeValue !== want) n.nodeValue = want;
  } else if (n.nodeType === 1) {
    let o = ORIG_ATTR.get(n);
    for (const a of ATTRS) {
      if (!n.hasAttribute(a)) continue;
      const v = n.getAttribute(a);
      if (!o) { o = {}; ORIG_ATTR.set(n, o); }
      if (o[a] === undefined || (v !== o[a].lt && v !== o[a].en)) o[a] = { lt: v, en: null };
      const want = LANG === 'en' ? (o[a].en = tr(o[a].lt)) : o[a].lt;
      if (v !== want) n.setAttribute(a, want);
    }
    for (const c of n.childNodes) trNode(c);
  }
}

function trAll() {
  applying = true;
  try { trNode(document.body || document.documentElement); if (document.title) document.title = tr(document.title); }
  finally { applying = false; }
}

const trObserver = new MutationObserver(muts => {
  if (applying) return;
  applying = true;
  try {
    for (const m of muts) {
      if (m.type === 'characterData') trNode(m.target);
      else if (m.type === 'attributes') trNode(m.target);
      else for (const n of m.addedNodes) trNode(n);
    }
  } finally { applying = false; }
});

function setLanguage(l) {
  l = l === 'en' ? 'en' : 'lt';
  if (l === LANG && document.documentElement.lang === l) return;
  LANG = l;
  document.documentElement.lang = l;
  if (typeof setDateLanguage === 'function') setDateLanguage(l);
  trAll();
}

document.addEventListener('DOMContentLoaded', () => {
  trObserver.observe(document.documentElement, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ATTRS });
  trAll();
});
