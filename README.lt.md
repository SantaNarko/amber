# Amber

**Mac stiliaus apvalkalas Windows 10/11.** Viena `Amber.exe` programa, kurią paleidus Windows gauna:

- **Meniu juostą** viršuje: gintaro lašo meniu, aktyvios programos pavadinimas ir meniu (Failas, Taisyti, Rodinys, Langas), Wi‑Fi, garsas, baterija, klaviatūros kalba, kalendorius ir **Valdymo centras** (šviesumas, garsas, tamsus režimas).
- **Doką** apačioje su didinimu, veikiančių programų taškeliais, tempimu tvarkai keisti, dešinio pelės klavišo meniu ir šiukšline.
- **Programas** (kaip Launchpad): visos kompiuterio programos per visą ekraną su paieška.
- **Paiešką** (kaip Spotlight, `Alt + Tarpas`): programos, failai, nustatymai, skaičiuotuvas, paieška internete.
- **Failus** (kaip Finder): šoninė juosta, piktogramų ir sąrašo rodiniai, greita peržiūra (`Tarpas`), pervadinimas (`F2`), kopijavimas, tempimas į aplankus.
- **Nustatymus** (kaip System Settings): išvaizda ir akcento spalva, dokas, ekrano užsklandos (6 savos Amber užsklandos), garsas, ekranas, Wi‑Fi, baterija, spartieji klavišai, informacija apie kompiuterį.

Windows užduočių juosta, kol veikia Amber, paslepiama. Išeinant ji grąžinama, o jei Amber kada nors „nulūžtų“, ją grąžina mažas sargas (watchdog).

## Nauja 1.1

- **Anglų kalba** – Amber kalba taip pat, kaip Windows; pakeisti: *Nustatymai → Bendrieji → Kalba*
- **Orai meniu juostoje** – temperatūra šalia laikrodžio, spustelėjus – 5 dienų prognozė. Miestą pasirinkite *Nustatymai → Meniu juosta* (duomenys: Open-Meteo)
- **Aktyvūs kampai** – palaikykite pelę ekrano kampe: Programos, Paieška, darbalaukis, užduočių rodinys, užrakinimas ar Nustatymai (*Nustatymai → Darbalaukis ir dokas*)
- **Užsklanda keičiasi per dieną** – rytą rūkas, dieną Baltija, vakare gintaras, naktį – naktis (*Nustatymai → Ekrano užsklanda*)
- **Vienetų konvertavimas Paieškoje** – `10 km į mi`, `30 c į f`, `5 kg į lb`, `100 km/h mph`…

## Kaip paleisti

1. Atsisiųskite `Amber.exe` ir paleiskite.
2. Jei Windows parodys „Windows apsaugojo jūsų kompiuterį“, spauskite **Daugiau informacijos → Vis tiek paleisti** (programa nepasirašyta sertifikatu).
3. Reikia „Microsoft Edge WebView2 Runtime“ – Windows 10/11 jį dažniausiai jau turi.

**Išeiti:** gintaro lašo meniu → *Išeiti iš Amber* (arba Nustatymai → Bendrieji).

## Islet

Jei šalia `Amber.exe` (arba Atsisiuntimuose, Darbalaukyje, Dokumentuose) yra `Islet.exe`, jį galima paleisti kartu su Amber: Nustatymai → Bendrieji.

## Kaip sukurta

Go + Win32 + WebView2 (be Electron). Sąsaja – HTML/CSS/JS faile `web/`, įdėta į exe.
Kompiliuoti iš Linux ar macOS: `./build.sh` (reikia Go 1.24+). Priklausomybės yra `third_party/`.

Duomenys ir nustatymai: `%APPDATA%\Amber`.
