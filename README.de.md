<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/logo/svg/schnapp-logo-dunkel.svg">
    <img alt="schnapp — Screenshots für Linux" src="brand/logo/svg/schnapp-logo-hell.svg" width="520">
  </picture>
</p>

# Schnapp

*[English](README.md) · Deutsch*

**Screenshot- und Beschriftungswerkzeug für Linux unter Wayland.** **Druck** drücken, über einen
Bereich ziehen, und das Bildschirmfoto liegt in der Bibliothek und ist im Editor offen: Pfeile, Kästen, Text,
Schritt-Nummern und Stempel setzen, Geheimes endgültig schwärzen, die Mitte einer langen Seite herausnehmen und das
Ergebnis kopieren, exportieren, drucken oder dorthin ziehen, wo es hin soll. Nebenbei ist Schnapp ein einfaches
Bildbearbeitungsprogramm.

![Der Editor von Schnapp: links die Werkzeugleiste, in der Mitte ein Bildschirmfoto mit Kasten, Schritt-Nummern, gebogenem Pfeil mit Beschriftung, Textmarker, geschwärztem Schlüssel und einer Reißnaht, wo ein Streifen des Diagramms herausgenommen ist, rechts die Leiste mit Schnellstilen, Farben und Ebenen](docs/images/editor.png)

## Funktionen

**Aufnehmen**
- Bereich (Voreinstellung, auf der Taste **Druck**), ein Monitor, alle Monitore als ein Bild, ein Fenster oder noch
  einmal der letzte Bereich.
- Verzögerung mit sichtbarem Countdown über dem gewählten Bereich, auf Wunsch mit Mauszeiger, Auslösegeräusch.
- Eine lange Seite als ein Bild (*Lange Seite aufnehmen*): Schnapp rollt den gewählten Bereich und setzt die Teile
  zusammen, oder du rollst selbst, während es weiter aufnimmt.
- Jedes Bildschirmfoto landet in einer Bibliothek (`~/Bilder/schnapp/JJJJ-MM/`, Ordner und Dateinamen einstellbar) mit
  Vorschauen, Schlagworten, Suche und einer Leiste der letzten Aufnahmen im Editor.

**Beschriften**
- Pfeile (gerade oder gebogen, neun Arten von Spitzen), Linien, Freihand-Striche, Textmarker, Kästen, Ellipsen,
  Vielecke.
- Text und umbrechende Textfelder, Sprech- und Gedankenblasen, Schritt-Nummern, die von selbst weiterzählen, zwölf
  Stempel.
- Eine Lupe, die eine Stelle daneben vergrößert, und ein Spotlight, das alles andere abdunkelt.
- Farben mit Deckkraft, Paletten, Pipette für den ganzen Bildschirm, Umrandungen, Schlagschatten, gestrichelte und
  gepunktete Linien, Schnellstile; jedes Werkzeug merkt sich seine eigenen Einstellungen.
- Ebenen mit Deckkraft, Gruppen, mehrere Objekte zugleich, ausrichten und verteilen, drehen, Einrasten mit
  Hilfslinien, Kopieren und Einfügen zwischen Bildschirmfotos, Rückgängig für alles.

**Wirklich schwärzen**
- Schwärzen, verpixeln oder weichzeichnen — als Rechteck, Ellipse, Lasso-Form oder mehrere Teile auf einmal.
- Schwärzen überschreibt die Pixel des Bilds selbst, auch im Original, das die Arbeitsdatei mitführt: Was geschwärzt
  ist, steht in keiner gespeicherten oder exportierten Datei.

**Zuschneiden, stauchen, rahmen**
- Zuschneiden ohne Verlust: Das Original bleibt in der Datei, der Zuschnitt lässt sich jederzeit zurücknehmen.
- Die Mitte einer langen Seite herausnehmen; die Naht zeigt gerissenes Papier, eine Welle oder Zacken.
- Rand hinzufügen, Ausgabegröße ändern, Rahmen, abgerundete Ecken oder Schlagschatten um das Bild.

**Weitergeben**
- In die Zwischenablage kopieren (die Kopie bleibt nach dem Schließen), oder den Text im Bild kopieren
  (Texterkennung, läuft lokal).
- Exportieren als PNG, JPEG, SVG, PDF, GIF oder WebP mit Vorschau des Ergebnisses und seiner Dateigröße; *Fürs Web
  exportieren* zeigt Original und komprimiertes Bild nebeneinander.
- Drucken mit Seitenvorschau, ein Bildschirmfoto in Dateimanager, Mail oder Chat ziehen.
- Einem Bild Titel, Autor, Copyright und Beschreibung geben (*Eigenschaften …*); ein Export trägt sie samt den
  Schlagworten der Bibliothek nur mit Haken bei *Metadaten mitschreiben*.

![Fürs Web exportieren: links das Original-PNG mit 109 kB, rechts ein PNG mit einer Palette aus 32 Farben mit 23 kB, darunter Format, Dithering und ein Regler für die Farben](docs/images/export-for-web.png)

**Für Skripte und KI-Agenten**
- Direkt in eine Datei aufnehmen, eine Datei exportieren oder ohne Fenster beschriften und schwärzen.
- Ein MCP-Server (`schnapp mcp`) für KI-Agenten, aus, bis du ihn erlaubst — siehe [`docs/agents.md`](docs/agents.md)
  (englisch).

Die Arbeitsdatei ist ein gewöhnliches PNG, die Bearbeitungsdaten stehen in zwei privaten Blöcken; jeder Bildbetrachter
zeigt sie also an. Das Format ist in [`docs/format.md`](docs/format.md) (englisch) festgelegt.

## Voraussetzungen

- Linux unter Wayland. Unter **KDE Plasma 6** nimmt KWin den Bildschirm auf. Unter Sway, Hyprland, labwc, niri,
  Wayfire und COSMIC nimmt Schnapp über deren Wayland-Protokolle zur Bildschirmaufnahme auf, sonst über das
  Desktop-Portal, etwa unter GNOME. Den Weg wählt Schnapp selbst; `[capture] backend` in
  [`docs/settings.md`](docs/settings.md) (englisch) legt ihn fest. Ausprobiert unter KDE Plasma und, verschachtelt,
  unter Sway, labwc, niri, Wayfire und COSMIC, dazu in Testmaschinen mit GNOME und mit Hyprland.
- Zum Bauen: Go 1.27 oder neuer, ein C-Compiler und die Entwicklungsdateien von `libwayland`, `libegl` und
  `libxkbcommon` (Debian/Ubuntu: `libwayland-dev libegl-dev libxkbcommon-dev`).
- Wahlweise `tesseract` mit den nötigen Sprachdaten für *Text aus dem Bild kopieren*; ohne nimmt Schnapp sein eigenes,
  langsameres Hilfsprogramm `schnapp-ocr` mit eingebautem Englisch und Deutsch.
- Wahlweise `canberra-gtk-play` oder `pw-play`/`paplay` mit einem Klangthema, das `camera-shutter` enthält, für das
  Auslösegeräusch; ohne sie bleiben Aufnahmen still.

## Installation

```sh
git clone https://github.com/Andiministrator/schnapp.git
cd schnapp
./install.sh
```

`install.sh` baut Schnapp und installiert es für den aktuellen Benutzer (die Version kommt aus `git describe`; ohne
erreichbaren Tag lautet sie `0.0.0-dev+<Hash>`, mit geänderten Dateien `0.0.0-dev+<Hash>.dirty`):

| Datei | Ort |
|---|---|
| Programm | `$PREFIX/bin/schnapp` (Voreinstellung `~/.local/bin/schnapp`) |
| Hilfsprogramm Texterkennung | `$PREFIX/bin/schnapp-ocr` (genutzt, wenn `tesseract` fehlt) |
| Desktop-Datei | `$XDG_DATA_HOME/applications/schnapp.desktop` (Voreinstellung `~/.local/share/applications/`) |
| Symbol | `$XDG_DATA_HOME/icons/hicolor/scalable/apps/schnapp.svg` |

`~/.local/bin` muss im `PATH` stehen. Die Desktop-Datei legt das Kürzel **Druck** für „Bereich aufnehmen“ fest und
nennt PNG und JPEG, so bieten Dateimanager Schnapp unter „Öffnen mit“ an; sie trägt den absoluten Pfad des Programms
(KDE Plasma 6.7 und älter binden die Aufnahme-Berechtigung daran). Spectacle nutzt ebenfalls **Druck**: Sind
beide installiert, Spectacles Kürzel in den Systemeinstellungen (Kurzbefehle) abschalten. Andere Desktops
übergehen das Kürzel der Desktop-Datei: Dort in den Tastatureinstellungen eine Taste auf `schnapp` legen, unter Sway
etwa `bindsym Print exec schnapp`. Scheitert der Bau von
`schnapp-ocr` (etwa ohne Netz für seine Go-Module), wird Schnapp trotzdem installiert und das Skript warnt.
Danach frischen die Desktop-Werkzeuge ihre Zwischenspeicher auf (Menüdatenbank; den Symbol-Zwischenspeicher nur, wenn es einen gibt).
`./install.sh --uninstall` entfernt genau diese vier Dateien, `./install.sh --help` nennt die Optionen.

### NixOS und Nix

Das Repository ist ein Nix-Flake (x86_64-linux). Es baut `schnapp` und `schnapp-ocr`, installiert Desktop-Datei und
Symbol und bringt Tesseract mit Englisch und Deutsch mit:

```sh
nix run github:Andiministrator/schnapp            # ausprobieren (unter NixOS; anderswo findet es den Grafiktreiber womöglich nicht)
nix profile install github:Andiministrator/schnapp
```

In einer NixOS-Konfiguration einen Release-Tag oder Commit festlegen und dem eigenen `nixpkgs` folgen lassen:

```nix
inputs.schnapp.url = "github:Andiministrator/schnapp/<tag>";
inputs.schnapp.inputs.nixpkgs.follows = "nixpkgs";
# …
environment.systemPackages = [ inputs.schnapp.packages.x86_64-linux.default ];
```

Das Auslösegeräusch braucht ein Abspielprogramm (`canberra-gtk-play`, `pw-play` oder `paplay`) und ein Klangthema mit
`camera-shutter` (etwa `sound-theme-freedesktop`) im System; fehlen sie, bleibt Schnapp still.

### Fedora, CentOS Stream, RHEL und Abkömmlinge (COPR)

Ein [COPR-Repository](https://copr.fedorainfracloud.org/coprs/andiministrator/schnapp/) führt Schnapp für Fedora 45 und
Rawhide, CentOS Stream 9 sowie EPEL 9 und 10 (für RHEL, AlmaLinux, Rocky und CentOS Stream 10), nur x86_64. Die
Installation ist geprüft unter Fedora 45, CentOS Stream 9 und 10, AlmaLinux 9 und 10 und Rocky Linux 9; RHEL selbst
ist ungeprüft.

```sh
sudo dnf copr enable andiministrator/schnapp
sudo dnf install schnapp
```

Aktualisierungen kommen danach mit `dnf upgrade`. Fehlt `dnf copr` (Minimalinstallation), vorher `dnf-plugins-core`
installieren. EPEL ist nicht nötig.

### Debian, Ubuntu, Fedora und Arch (openSUSE ungeprüft)

Jede Version trägt ein `.deb`, ein `.rpm` und ein Arch-Paket auf der [Release-Seite](https://github.com/Andiministrator/schnapp/releases). Bauen lassen sie sich
auch selbst (braucht Go, git und nur für die Prüfung docker): `packaging/bauen.sh` legt ein `.deb`, ein `.rpm` und ein Arch-Paket nach `tmp/pakete/`,
installiert wird mit `apt install ./schnapp_….deb`, `dnf install ./schnapp-….rpm` oder
`pacman -U schnapp-….pkg.tar.zst`. Unter Arch geht auch `makepkg -si` mit `packaging/aur/PKGBUILD`.

### AppImage

Für andere Distributionen gibt es ein AppImage (x86_64, glibc ab 2.34, Wayland-Desktop) auf der
[Release-Seite](https://github.com/Andiministrator/schnapp/releases); `packaging/appimage/bauen.sh` baut es in einem Container (docker) nach `tmp/appimage/`. Es bringt keine eigenen Bibliotheken mit; Wayland, EGL und
xkbcommon kommen vom System. Unter KDE Plasma 6.7 und älter kann das AppImage nicht aufnehmen (KWin bindet die
Berechtigung an den Pfad eines installierten Programms); dort ein Paket oder `install.sh` nehmen.

### Flatpak

Seit Version 0.14.1 gibt es Schnapp als Flatpak aus einem eigenen Repository (x86_64, Wayland-Desktop). Mit
Updates installieren:

```sh
flatpak install https://andiministrator.github.io/schnapp/schnapp.flatpakref
```

Updates kommen dann mit `flatpak update` oder in Discover und GNOME Software. Die Laufzeit kommt von Flathub, flatpak
richtet diese Quelle ein, falls sie fehlt. Jede Release trägt außerdem eine `.flatpak`-Datei zum Installieren ohne das
Repository. Sie bekommt keine Updates, dafür über die `.flatpakref` installieren. Auf Flathub ist Schnapp nicht.

In der Sandbox darf Schnapp nur nach `~/Bilder/schnapp` schreiben, in den voreingestellten Bibliotheksordner. Einen
anderen Ordner vorher freigeben, etwa `flatpak override --user --filesystem=~/Dokumente io.github.andiministrator.Schnapp`.

Die Schnittstelle für Agenten (`schnapp mcp`) geht im Flatpak noch nicht. Die Sandbox kann die Einstellungen für
Agenten nicht lesen, darum wird jeder Aufruf abgelehnt, der eine Einwilligung braucht. Für Agenten bis dahin ein Paket nehmen.

## Erste Schritte

1. **Druck** drücken (oder `schnapp` aufrufen). Der Bildschirm friert ein; über den gewünschten Teil ziehen. **Esc**
   bricht ab.
2. Der Editor öffnet sich mit dem Bildschirmfoto, das schon in der Bibliothek liegt.
3. Ein Werkzeug per Taste oder links in der Werkzeugleiste wählen und zeichnen. **Esc** geht einen Schritt zurück,
   **Strg+Z** nimmt zurück.
4. **Strg+C** kopiert das fertige Bild, **Strg+Umschalt+E** exportiert es, **Strg+W** schließt. Änderungen werden
   beim Schließen gespeichert.

**F1** im Editor zeigt alle Tastenkürzel; jede Aktion steht auch in den Menüs. Die wichtigsten:

| Taste | Werkzeug | Taste | Werkzeug | Taste | Werkzeug |
|---|---|---|---|---|---|
| **V** | Auswählen | **T** | Text | **B** | Schwärzen |
| **A** | Pfeil | **K** | Sprechblase | **P** | Verpixeln |
| **I** | Linie | **N** | Schritt-Nummer | **U** | Weichzeichnen |
| **F** | Freihand | **S** | Stempel | **Q** | Bereich (Form kopieren, zuschneiden, schwärzen) |
| **H** | Textmarker | **M** | Lupe | **C** | Zuschneiden |
| **R** / **E** / **G** | Kasten / Ellipse / Vieleck | **L** | Spotlight | **X** | Stauchen |

| Taste | Aktion | Taste | Aktion |
|---|---|---|---|
| **Strg+Z** / **Strg+Umschalt+Z** | Rückgängig / wiederholen | **Strg+C** / **Strg+V** | Bild oder Beschriftungen kopieren / Beschriftungen einfügen |
| **Strg+S** | Speichern | **Strg+Umschalt+E** | Exportieren mit Vorschau |
| **Strg+N** | Neue Aufnahme | **Strg+Alt+Umschalt+E** | Fürs Web exportieren |
| **Strg+O** | Datei öffnen | **Strg+P** | Drucken |
| **Strg+0** / **Strg+1** | Einpassen / 100 % | **Strg+Umschalt+T** | Text aus dem Bild kopieren |
| **Strg+G** | Gruppieren | **Strg+Umschalt+L** | Bibliothek |
| **Leertaste**+Ziehen | Ansicht verschieben | **Strg+,** | Einstellungen |

Häufige Aufrufe:

| Aufruf | Was passiert |
|---|---|
| `schnapp` | einen Bereich aufnehmen (Voreinstellung) |
| `schnapp --screen` / `--window` / `--repeat` | einen Monitor, ein Fenster oder noch einmal den letzten Bereich aufnehmen |
| `schnapp --scroll` | eine lange Seite aufnehmen: Bereich wählen, Schnapp rollt und setzt die Teile zusammen |
| `schnapp --delay=5` | nach einem Countdown von 5 Sekunden aufnehmen |
| `schnapp DATEI` | ein PNG oder JPEG im Editor öffnen |
| `schnapp --output=bild.png` | direkt in eine Datei aufnehmen, ohne Bibliothek und Editor |
| `schnapp --help` | alle Optionen |

Die [Anleitung](docs/guide.de.md) beschreibt jedes Werkzeug, jedes Menü, jede Taste und jede Option der Kommandozeile
im Einzelnen.

## Dokumentation

- [Anleitung](docs/guide.de.md) — Editor, Bibliothek und Kommandozeile im Einzelnen.
- [Einstellungen](docs/settings.md) (englisch) — `settings.ini` und die übrigen Einstellungsdateien, Export und Import.
- [Skripte und KI-Agenten](docs/agents.md) (englisch) — `--output`, `--export`, `--annotate` und der MCP-Server.
- [Dateiformat](docs/format.md) (englisch) — die Arbeitsdatei (PNG mit den Blöcken `snAP` und `snAO`), Beispiele in
  `testdata/format/`.
- [Mitarbeiten](CONTRIBUTING.de.md) — wie das Projekt entsteht und wie man es baut und prüft.

Nutzer-Dokumente gibt es auf Englisch und Deutsch. Die Arbeitsdokumente des Projekts — Anforderungen,
Architekturentscheidungen (`docs/adr/`), QA-Checklisten, Befunde, Recherchen (`knowledge/`) und das Corporate Design
(`brand/`) — sind deutsch.

## Stand

Version 0.14.1 kommt als Flatpak aus einem eigenen Repository, mit Updates. Version 0.14.0 lässt Ordner und Dateinamen der Aufnahmen wählen, mit Platzhaltern für Datum, Uhrzeit, einen Zähler,
den Monitor und unter KDE Fenstertitel und Programm, und ist für die Flatpak-Sandbox vorbereitet. Version 0.13.0 nahm erstmals nicht nur
unter KDE Plasma auf. Unter GNOME und anderen Desktops nutzt sie das Desktop-Portal. Unter Sway, Hyprland, labwc, niri, Wayfire und COSMIC nutzt sie deren Wayland-Protokolle. GNOME und
Hyprland sind in Testmaschinen erprobt. Version 0.12.0 prüfte, wie der Desktop Bildschirmfotos
erlaubt, und sagte klar, wenn dort etwas nicht geht (`[capture] backend`), und `nix develop` richtete alles für die
Entwicklung ein. Version 0.11.0 davor nahm
lange Seiten durch Rollen auf, gab Bildern Titel, Autor, Copyright und Beschreibung, die ein Export nur mit *Metadaten
mitschreiben* enthält, und brachte ein COPR-Repository für Fedora und RHEL. Version 0.10.0 war die erste Version mit Paketen: deb, rpm, Arch und ein AppImage auf der
[Release-Seite](https://github.com/Andiministrator/schnapp/releases), dazu ein Nix-Flake für NixOS. Version 0.9.0 brachte verzögerte Aufnahme mit sichtbarem Countdown, Auslösegeräusch,
Pipette für den ganzen Bildschirm, die Dialoge für Bildgröße und Rand, Druck- und Exportvorschau, GIF, WebP und PNG
mit Palette sowie *Fürs Web exportieren*. Version 0.8.0 davor brachte Ellipsen, Vielecke, Freihand-Linien, den
Textmarker, Pfeilspitzen und Stricharten, Stempel und Spotlights; Drehen, Gruppieren, Ausrichten, Schlagschatten und
Umrandungen; das Werkzeug Bereich mit jeder Form; Bildgröße, Rand, Rahmen und Drucken; Beschriftungen zwischen
Aufnahmen kopieren, Aufnahmen in andere Programme ziehen und die Einstellungen exportieren und importieren.

Geplant:
- Pakete: Schnapp im AUR (sobald das AUR wieder neue Konten annimmt) und in nixpkgs.
- Eine Stempelsammlung mit Suche und eigenen Stempeln.

## Aus dem Quelltext bauen

Gio braucht cgo und die Build-Tags `novulkan,nox11`; sie werden über `GOFLAGS` übergeben (die Go-Umgebung bleibt
unverändert):

```sh
export GOFLAGS=-tags=novulkan,nox11
go build -trimpath -o schnapp ./cmd/schnapp
go vet ./... && go test ./...
```

| Pfad | Was es ist | Prüfen |
|---|---|---|
| `.` (Wurzel) | Go-Modul `github.com/Andiministrator/schnapp`: das Programm `cmd/schnapp` und seine Pakete unter `internal/` (Aufnahme über KWin, Dokumentmodell, Dateiformat und Exporte, Renderer, Bibliothek, Einstellungen, Editor in Gio, Übersetzungen in `internal/po/`) | `go vet ./... && go test ./...` (mit `GOFLAGS` wie oben) |
| `ocr/` | Go-Modul des Hilfsprogramms `schnapp-ocr` (Tesseract als WebAssembly) | `cd ocr && go vet ./... && go test ./...` |
| `draw/` | Go-Modul `github.com/Andiministrator/schnapp/draw`: SVG lesen, Rasterer mit Kantenglättung, Rechenhilfen (nur Standardbibliothek) | `cd draw && go vet ./... && go test ./...` |
| `brand/` | Logo, Farben und Corporate Design ([`brand/corporate-design.md`](brand/corporate-design.md), mit PDF) | `cd brand/werkzeug && go run . paket` erzeugt die Logo-Dateien neu |
| `third_party/gio/` | [Gio](https://gioui.org) mit unserem Patch (Vollbild auf gewähltem Monitor, gebrochene Skalierung, Mauszeiger bei gemischten Skalen, Bilder in der Zwischenablage, multiplizierendes Mischen), eingebunden per `replace` in `go.mod` | `third_party/gio-patch.sh pruefen`, siehe [`third_party/README.md`](third_party/README.md) |
| `packaging/` | Paketbeschreibung für deb, rpm und Arch ([nfpm](https://nfpm.goreleaser.com)), das AUR-`PKGBUILD`, das `package.nix` für nixpkgs und die COPR-Spec | `packaging/bauen.sh` baut die drei Pakete nach `tmp/pakete/`, `packaging/pruefen.sh` installiert und startet sie in Containern mit Debian, Ubuntu, Fedora und Arch (docker), `packaging/aur/pruefen.sh` baut das `PKGBUILD` mit `makepkg`, `packaging/nixpkgs/pruefen.sh` baut das `package.nix` für nixpkgs gegen den aktuellen nixpkgs-Stand, `packaging/copr/pruefen.sh` baut und installiert das COPR-RPM in Fedora- und CentOS-Stream-Containern, `packaging/appimage/bauen.sh` und `pruefen.sh` bauen und prüfen das AppImage |
| `flake.nix` | Nix-Flake (siehe [NixOS und Nix](#nixos-und-nix)) | `nix flake check` |

## Hinweis zu KI

Der Großteil von Code und Dokumentation in diesem Repository wird von einem KI-Modell (Anthropic Claude) unter
Anleitung und Prüfung des Maintainers geschrieben. Entscheidungen stehen in `docs/adr/`. Siehe
[`CONTRIBUTING.de.md`](CONTRIBUTING.de.md).

## Lizenz

GPL-3.0-or-later, siehe [`LICENSE`](LICENSE). Das Logo nutzt Umrisse von Open Sans (SIL Open Font License 1.1). Die in `schnapp` einkompilierten Go-Module stehen mit ihren Lizenzen in [`THIRD-PARTY-LICENSES/`](THIRD-PARTY-LICENSES/README.md). Mitgelieferter Fremdcode behält seine eigene Lizenz: Der Gio-Patch
(`third_party/gio-ausgabe.patch`, angewandt in `third_party/gio/`) gilt für Gio (Unlicense OR MIT) und enthält aus
wayland-protocols erzeugten Code (MIT); `internal/raster16` stammt aus golang.org/x/image/vector (BSD-3-Clause, siehe
`internal/raster16/LICENSE`). Das Hilfsprogramm `schnapp-ocr` (Modul `ocr/`) enthält Tesseract, Leptonica und
weitere Fremdteile, aufgeführt mit ihren Lizenzen in [`ocr/THIRD-PARTY-LICENSES/`](ocr/THIRD-PARTY-LICENSES/README.md);
diese Software beruht zum Teil auf der Arbeit der Independent JPEG Group.
