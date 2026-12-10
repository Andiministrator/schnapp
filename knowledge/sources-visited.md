# Besuchte Quellen

Log **aller** URLs, die für dieses Projekt besucht wurden — auch Fehlschläge.
**Vor jeder Web-Recherche hier prüfen**, ob die URL schon besucht wurde und wann.
Nur erneut abrufen, wenn der letzte Besuch veraltet ist (siehe Aktualitäts-Sichtung)
oder sich die Frage geändert hat.

**Eine Zeile pro URL.** Wird eine URL erneut besucht, wird **„Letzter Besuch" aktualisiert**
(und ggf. Status/Inhalt) — keine zweite Zeile. „Erstbesuch" bleibt stehen.
(Format übernommen aus einem anderen Projekt des Maintainers, Festlegung Andi 2026-09-25, für Schnapp 2026-11-19.)

**Format:** `| URL | Letzter Besuch | Erstbesuch | Status | Weg | Inhalt | Zieldatei |`

- **Datum:** ISO `YYYY-MM-DD`
- **Status:**
  - `live` — erreichbar, Inhalt gelesen
  - `indirect` — Original nicht erreichbar oder nicht geöffnet, Inhalt über Sekundärquelle (Suchtreffer-Auszug, Archiv)
  - `broken` — 404, DNS-Fehler, dauerhaft nicht erreichbar
  - `blocked` — Login, 403, JS-Challenge o. ä. verhindern anonymen Zugriff
  - `redirect` — leitet auf eine andere URL/Domain weiter (Ziel im Feld „Inhalt")
  - `leer` — erreichbar, aber für die Frage ohne Ertrag
- **Weg:** `WebFetch` · `WebSearch` (Treffer nur aus der Suchergebnisliste, Seite nicht geöffnet) · `Browser` · `curl` · `Download`
- **Zieldatei:** Datei in `knowledge/` oder `docs/`, in die der Inhalt eingeflossen ist, sonst `—`

Suchanfragen selbst (ohne geöffnete Seite) stehen im Abschnitt „Suchanfragen" am Ende, mit Datum.

**Zählstände werden gemessen, nicht fortgeschrieben:**

```bash
awk -F'|' '/^\| *http/ {gsub(/ /,"",$5); print $5}' knowledge/sources-visited.md | sort | uniq -c
```

## Aktualitäts-Sichtung

Halbjährlich: Zeilen, deren „Letzter Besuch" älter als 12 Monate ist, auf Veränderung prüfen
(KWin-Schnittstellen, Plattformregeln und Lizenzen ändern sich). Ergebnis hier eintragen.

- Letzte Sichtung: — (Log angelegt 2026-11-19) · Nächste: ~2027-05

## Methoden & Zugangshürden

Was beim Abrufen auffiel (Sperren, Umwege, verlässliche Primärquellen).

- **KWin-Quelltext** (2026-11-19): `invent.kde.org/<gruppe>/<repo>/-/raw/master/<pfad>` per WebFetch lesbar.
  WebFetch gibt LGPL-Dateien nur sinngemäß wieder, nicht wörtlich → für Wortlaut per `curl` holen.
  Installierte `.desktop`-Dateien unter `/usr/share/applications/` sind eine verlässliche Primärquelle (Spectacle).
- **Flathub-API** (2026-11-19): `flathub.org/api/v2/search?q=…` per GET → 405; Suche erwartet vermutlich POST.

---

## Plattformen und Regeln zu KI-Code

| URL | Letzter Besuch | Erstbesuch | Status | Weg | Inhalt | Zieldatei |
|---|---|---|---|---|---|---|
| https://gioui.org/doc/contribute | 2026-11-21 | 2026-11-21 | 200 | web-fetch | Mailingliste gio-patches (Hauptweg), PRs am GitHub-Spiegel als Ersatz, Sign-off Pflicht, Präfix PATCH gio, kein SourceHut-Konto nötig, nichts zu KI-Code | topics/plattformen-und-ki-regeln.md |
| https://codeberg.org/codeberg/org/src/branch/main/TermsOfUse.md | 2026-11-19 | 2026-11-19 | live | WebFetch | § 2 Abs. 1 Nr. 7: überwiegend KI-geschriebene Projekte verboten | topics/plattformen-und-ki-regeln.md |
| https://linuxiac.com/codeberg-bans-projects-mostly-written-by-generative-ai/ | 2026-11-19 | 2026-11-19 | indirect | WebSearch | Codeberg-Verbot Juli 2026, Abstimmung | topics/plattformen-und-ki-regeln.md |
| https://www.gamingonlinux.com/2026/10/flathub-walked-back-their-generative-ai-ban-replaced-with-a-disclosure-policy/ | 2026-11-19 | 2026-11-19 | indirect | WebSearch | Flathub: Offenlegung statt Verbot, Manifest/Einreichung ohne KI | topics/plattformen-und-ki-regeln.md |
| https://linuxiac.com/flathub-reverses-ai-generated-app-ban-now-requires-disclosure/ | 2026-11-19 | 2026-11-19 | indirect | WebSearch | dito | topics/plattformen-und-ki-regeln.md |

## KWin und Wayland

| URL | Letzter Besuch | Erstbesuch | Status | Weg | Inhalt | Zieldatei |
|---|---|---|---|---|---|---|
| https://invent.kde.org/libraries/plasma-wayland-protocols/-/raw/master/src/protocols/fake-input.xml | 2026-11-20 | 2026-11-20 | live | curl | org_kde_kwin_fake_input v6, Requests und Opcodes | topics/lehren.md |
| https://invent.kde.org/plasma/kwin/-/raw/master/src/backends/fakeinput/fakeinputbackend.cpp | 2026-11-20 | 2026-11-20 | live | curl (Pfad über GitLab-API tree) | authenticate setzt authenticated ohne Prüfung („TODO: make secure“) | topics/lehren.md |
| https://invent.kde.org/plasma/plasma-workspace/-/raw/master/klipper/klipper.kcfg | 2026-11-20 | 2026-11-20 | live | curl | `SaveImages` „Save images“, Voreinstellung false | topics/gio-wayland.md |
| https://invent.kde.org/plasma/plasma-workspace/-/raw/master/klipper/configdialog.cpp | 2026-11-20 | 2026-11-20 | live | curl | Bezeichnung „Image data copied explicitly“ unter „Include in history“ | topics/gio-wayland.md |
| https://invent.kde.org/plasma/plasma-workspace/-/raw/master/klipper/historymodel.cpp | 2026-11-20 | 2026-11-20 | live | curl | Bild ohne Text nur mit SaveImages oder `x-kde-force-image-copy` in den Verlauf | topics/gio-wayland.md |
| https://invent.kde.org/graphics/spectacle/-/raw/master/src/ExportManager.cpp | 2026-11-20 | 2026-11-20 | live | curl | Spectacle setzt `x-kde-force-image-copy` (leer) | topics/gio-wayland.md |
| https://invent.kde.org/plasma/kwin/-/raw/master/src/plugins/screenshot/org.kde.KWin.ScreenShot2.xml | 2026-11-19 | 2026-11-19 | live | WebFetch | Methoden, Optionen, Rückgabe, Pipe | topics/kwin-screenshot.md |
| https://invent.kde.org/plasma/kwin/-/raw/master/src/plugins/screenshot/screenshotdbusinterface2.cpp | 2026-11-19 | 2026-11-19 | live | WebFetch, curl | Pipe, raw-Format; Prüfung entfernt (nur noch determineCallerPid für hide-caller-windows) | topics/kwin-screenshot.md |
| https://invent.kde.org/plasma/kwin/-/raw/Plasma/6.7/src/plugins/screenshot/screenshotdbusinterface2.cpp | 2026-11-19 | 2026-11-19 | live | WebFetch (Sonnet-Agent #42) | checkPermissions ruft fetchRestrictedDBusInterfacesFromPid (F-76) | topics/kwin-screenshot.md |
| https://invent.kde.org/plasma/kwin/-/raw/Plasma/6.7/src/utils/serviceutils.h | 2026-11-19 | 2026-11-19 | live | WebFetch (Sonnet-Agent #42, nur Zusammenfassung) | exec() per QProcess::splitCommand zerlegt, kanonischer Pfad verglichen (F-76) | topics/kwin-screenshot.md |
| https://invent.kde.org/plasma/kwin/-/raw/Plasma/6.7/src/utils/serviceutils.cpp | 2026-11-19 | 2026-11-19 | 404 | WebFetch (Sonnet-Agent #42) | gibt es nicht (inline im Header), auch nicht in master | — |
| https://invent.kde.org/api/v4/projects/plasma%2Fkwin/repository/commits?path=src/plugins/screenshot/screenshotdbusinterface2.cpp | 2026-11-19 | 2026-11-19 | live | curl | Commit-Geschichte: 0ea31ae7 „Drop X-KDE-DBUS-Restricted-Interfaces“, 5be04288 „memfd“ | topics/kwin-screenshot.md |
| https://invent.kde.org/api/v4/projects/plasma%2Fkwin/repository/commits/0ea31ae7 (auch /diff, /refs?type=tag) | 2026-11-19 | 2026-11-19 | live | curl | Prüfung entfernt 18.06.2026, Tags v6.7.90–v6.8.3; alter Code checkPermissions, KWIN_SCREENSHOT_NO_PERMISSION_CHECKS | sources/kwin-screenshot-berechtigung.md |
| https://invent.kde.org/api/v4/projects/plasma%2Fkwin/repository/commits/5be04288 (auch /diff, /refs?type=tag) | 2026-11-19 | 2026-11-19 | live | curl | ScreenShot3 mit memfd, 17.11.2026, in keinem Tag | sources/kwin-screenshot-berechtigung.md |
| https://invent.kde.org/plasma/kwin/-/raw/master/src/plugins/screenshot/org.kde.KWin.ScreenShot3.xml | 2026-11-19 | 2026-11-19 | live | curl | Methoden wie ScreenShot2, fd h als Ausgabe | topics/kwin-screenshot.md |
| https://invent.kde.org/api/v4/projects/plasma%2Fkwin/search?scope=blobs | 2026-11-19 | 2026-11-19 | blocked | curl | 401, Codesuche nur angemeldet | — |
| https://sourceware.org/git/?p=glibc.git;a=blob_plain;f=intl/dcigettext.c;hb=HEAD | 2026-11-19 | 2026-11-19 | live | curl | guess_category_value: LANGUAGE ignoriert bei Locale C/C.<enc> (nicht POSIX); Liste endet bei C, C.<enc>, POSIX | docs/adr/0014-mehrsprachigkeit.md (Nachtrag 1, F-44) |
| https://invent.kde.org/plasma/spectacle/-/raw/master/desktop/org.kde.spectacle.desktop | 2026-11-19 | 2026-11-19 | broken | curl | 404 — die Datei heißt .desktop.cmake | — |
| https://invent.kde.org/api/v4/projects/plasma%2Fspectacle/repository/tree (path=, desktop, src) | 2026-11-19 | 2026-11-19 | live | curl | Dateilisten zum Auffinden | — |
| https://invent.kde.org/plasma/spectacle/-/raw/master/desktop/org.kde.spectacle.desktop.cmake | 2026-11-19 | 2026-11-19 | live | curl | X-KDE-Shortcuts im Hauptteil und je Desktop-Aktion (Print, Shift+Print, Meta+Print …) | docs/adr/0017-tastenkuerzel.md |
| https://invent.kde.org/plasma/spectacle/-/raw/master/src/ShortcutActions.cpp | 2026-11-19 | 2026-11-19 | live | curl | Kürzel-Namen passen zu den Aktionen der .desktop-Datei | docs/adr/0017-tastenkuerzel.md |
| https://bugs.kde.org/show_bug.cgi?id=435696 | 2026-11-19 | 2026-11-19 | indirect | WebSearch | Exec-Pfad muss absolut sein | topics/kwin-screenshot.md |
| https://mail.kde.org/pipermail/kde-frameworks-devel/2020-June/111948.html | 2026-11-19 | 2026-11-19 | indirect | WebSearch | Einführung X-KDE-DBUS-Restricted-Interfaces | topics/kwin-screenshot.md |
| https://gitlab.freedesktop.org/wayland/wayland-protocols/-/raw/1.45/staging/fractional-scale/fractional-scale-v1.xml | 2026-11-19 | 2026-11-19 | live | curl | Protokoll gebrochene Skalierung (preferred_scale in 1/120) | extern/gio-ausgabe.patch (erzeugter Code) |
| https://gitlab.freedesktop.org/wayland/wayland-protocols/-/raw/1.45/stable/viewporter/viewporter.xml | 2026-11-19 | 2026-11-19 | live | curl | Protokoll Viewport (Zielgröße der Fläche) | extern/gio-ausgabe.patch (erzeugter Code) |

## Name und Lizenz

| URL | Letzter Besuch | Erstbesuch | Status | Weg | Inhalt | Zieldatei |
|---|---|---|---|---|---|---|
| https://api.github.com/search/repositories?q=schnapp+in:name | 2026-11-19 | 2026-11-19 | live | curl | 129 Treffer, pricerc/schnapp ähnlich | docs/open-decisions.md (E-08) |
| https://aur.archlinux.org/rpc/v5/search/schnapp | 2026-11-19 | 2026-11-19 | live | curl | 0 Treffer | docs/open-decisions.md (E-08) |
| https://flathub.org/api/v2/search?q=schnapp | 2026-11-19 | 2026-11-19 | leer | curl | HTTP 405 (falsche Methode, kein Ergebnis) | — |
| https://api.github.com/repos/Andiministrator/schnapp/commits/main | 2026-11-19 | 2026-11-19 | live | curl | Autor/Committer = noreply-Adresse | docs/findings.md (F-1) |
| https://api.github.com/repos/Andiministrator/schnapp/actions/runs | 2026-11-21 | 2026-11-19 | live | curl | CI-Lauf test: success; 21.11.: Status der CI-Läufe #154–#170 | — |
| https://api.github.com/repos/gioui/gio/pulls/204 (und /205, /issues/…/comments, /pulls/…/reviews) | 2026-11-24 | 2026-11-24 | live | curl | Review-Stand der Gio-PRs (Review zu #204, Kommentare zu #205); nach dem Posting Titel und Kopf-Commits geprüft | Karte #157 |
| https://www.gnu.org/licenses/gpl-3.0.txt | 2026-11-19 | 2026-11-19 | live | curl | GPL-3.0-Text | LICENSE |
| https://api.github.com/repos/Andiministrator/schnapp/commits/<sha>/check-runs | 2026-11-24 | 2026-11-23 | live | curl | CI-Status je Commit: e08a477 rot (wurzel), ab 1cb0d08 grün; 24.11.: 14aee47 grün, d6a182b grün (F-602) | docs/findings.archive.md (F-527) |
| https://api.github.com/repos/Andiministrator/schnapp/actions/jobs/138058366566/logs | 2026-12-05 | 2026-11-23 | 403 | curl | Job-Log nur angemeldet („Must have admin rights“), wie in Lehren vermerkt; 05.12. erneut 403 für Job 145667243178 (Sprint-Abschluss 14) | — |
| https://github.com/Andiministrator/schnapp/actions/runs/45279053677/job/138058366566 | 2026-11-23 | 2026-11-23 | live | Chrome (nur lesen, Tab zu) | Schritt „Editor-Zeichnen ohne Fenster“: beide Tests SKIP, `gl: no OpenGL implementation could be loaded (libGLESv2.so.3.0, .so.2)` → F-602 | tmp/sprint12/ci/f602-ci-befund.md |
| https://github.com/Andiministrator/schnapp/actions/runs/45170788427/job/137679469084 | 2026-11-23 | 2026-11-23 | live | Chrome (nur lesen) | Job-Log: TestAbbruchWaehrendDesAufrufs rot unter -race | docs/findings.archive.md (F-527) |
| https://www.techsmith.com/snagit/ | 2026-11-23 | 2026-11-23 | live | Chrome (nur lesen, Cookie-Banner nicht bedient) | Seite trägt Camtasia-Marke, Snagit-Symbol nicht sichtbar | — |
| https://en.wikipedia.org/wiki/Snagit | 2026-11-23 | 2026-11-23 | live | Chrome (nur lesen) | Symbole: weißes, kantiges S auf blauer Kachel; Snagit Capture auf rot-oranger Kachel | Board-Karte #217 |
| https://techsmith.com/blog/wp-content/uploads/2025/01/Snagit-Help-2024-EN.pdf | 2026-11-23 | 2026-11-23 | live | WebSearch-Auszug | Markenliste nennt „S Icon“ als TechSmith-Marke | Board-Karte #217 |

## GitHub Actions: Node-24-Fassungen und SHA-Pinning (Sprint 9, Karte #29, F-43/F-309)

| URL | Letzter Besuch | Erstbesuch | Status | Weg | Inhalt | Zieldatei |
|---|---|---|---|---|---|---|
| https://api.github.com/repos/actions/checkout/releases/latest | 2026-11-21 | 2026-11-21 | live | curl | neueste Fassung v7.0.1 (veröffentlicht 2026-07-20) | knowledge/sources/github-actions-node24.md |
| https://api.github.com/repos/actions/setup-go/releases/latest | 2026-11-21 | 2026-11-21 | live | curl | neueste Fassung v7.1.0 (veröffentlicht 2026-11-17) | knowledge/sources/github-actions-node24.md |
| https://raw.githubusercontent.com/actions/checkout/v7.0.1/action.yml | 2026-11-21 | 2026-11-21 | live | curl | `runs.using: node24` (Zeile 116) | knowledge/sources/github-actions-node24.md |
| https://raw.githubusercontent.com/actions/setup-go/v7.1.0/action.yml | 2026-11-21 | 2026-11-21 | live | curl | `runs.using: 'node24'` (Zeile 48); Eingabe `cache` Standard `true` | knowledge/sources/github-actions-node24.md |
| https://api.github.com/repos/actions/checkout/git/ref/tags/v7.0.1 | 2026-11-21 | 2026-11-21 | live | curl | leichtes Tag, zeigt direkt auf Commit 3d3c42e5 | knowledge/sources/github-actions-node24.md |
| https://api.github.com/repos/actions/setup-go/git/ref/tags/v7.1.0 | 2026-11-21 | 2026-11-21 | live | curl | leichtes Tag, zeigt direkt auf Commit d8cbb804 | knowledge/sources/github-actions-node24.md |
| https://api.github.com/repos/actions/checkout/releases?per_page=8 | 2026-11-21 | 2026-11-21 | live | curl | Release-Notes v7.0.0, v7.0.1, v6.1.0 (Bruchänderung Fork-PR nur bei pull_request_target/workflow_run) | knowledge/sources/github-actions-node24.md |
| https://api.github.com/repos/actions/setup-go/releases?per_page=8 | 2026-11-21 | 2026-11-21 | live | curl | Release-Notes v7.0.0 (ESM), v7.1.0, v6.2.0 | knowledge/sources/github-actions-node24.md |
| https://api.github.com/repos/actions/checkout/releases/tags/v6.0.0 | 2026-11-21 | 2026-11-21 | live | curl | Release-Notes v6.0.0 (Zugangsdaten in separater Datei) | knowledge/sources/github-actions-node24.md |
| https://api.github.com/repos/Andiministrator/schnapp/commits/<sha>/check-runs, …/check-runs/<id>/annotations | 2026-11-21 | 2026-11-21 | live | curl | Annotationen: Lauf #158 eine („Node.js 20 is deprecated“), #159 keine (F-309) | knowledge/topics/lehren.md (Sprint 9) |
| https://api.github.com/repos/actions/checkout/releases/latest, …/actions/setup-go/releases/latest | 2026-12-05 | 2026-11-24 | live | curl | CI-Pins beim Sprint-Abschluss 12: checkout v7.0.1, setup-go v7.1.0 — beide aktuell (F-316); 05.12. unverändert v7.0.1 / v7.1.0; actions/cache v6.1.0, actions/upload-artifact v7.0.2 (nicht gepinnt) | Recap 🏁 Sprint 12 |

## Model Context Protocol (Karte #173, ADR-0030 Nachtrag 2)

| URL | Letzter Besuch | Erstbesuch | Status | Weg | Inhalt | Zieldatei |
|---|---|---|---|---|---|---|
| https://modelcontextprotocol.io/specification/2026-07-28/changelog | 2026-11-22 | 2026-11-22 | live | WebFetch | Handshake, ping, setLevel entfallen; `resultType`; `-32022` | `knowledge/sources/mcp-2026-07-28.md` |
| https://modelcontextprotocol.io/docs/2026-07-28/learn/versioning | 2026-11-22 | 2026-11-22 | live | WebFetch | aktuelle Version 2026-07-28; Zwei-Epochen-Regel | `knowledge/sources/mcp-2026-07-28.md` |
| https://modelcontextprotocol.io/specification/2026-07-28/basic/lifecycle | 2026-11-22 | 2026-11-22 | live | WebFetch | „Versioning and Compatibility“ | `knowledge/sources/mcp-2026-07-28.md` |
| https://modelcontextprotocol.io/specification/2026-07-28/basic/index | 2026-11-22 | 2026-11-22 | live | WebFetch | `_meta`-Schlüssel je Anfrage, `-32602` | `knowledge/sources/mcp-2026-07-28.md` |
| https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio | 2026-11-22 | 2026-11-22 | live | WebFetch | Zeilen-JSON, stdout nur Protokoll, Ende bei EOF, Probe mit `server/discover` | `knowledge/sources/mcp-2026-07-28.md` |
| https://modelcontextprotocol.io/specification/2026-07-28/server/discover | 2026-11-22 | 2026-11-22 | live | WebFetch | Antwortform `server/discover` | `knowledge/sources/mcp-2026-07-28.md` |
| https://modelcontextprotocol.io/specification/2026-07-28/server/tools | 2026-11-22 | 2026-11-22 | live | WebFetch | Werkzeug- und Ergebnisform, `isError`, Bildinhalt | `knowledge/sources/mcp-2026-07-28.md` |

## OCR (Karte #195, ADR-0035)

| URL | Letzter Besuch | Erstbesuch | Status | Weg | Inhalt | Zieldatei |
|---|---|---|---|---|---|---|
| https://blogs.kde.org/2025/11/15/this-week-in-plasma-ocr-in-spectacle-and-many-ui-improvements/ | 2026-11-24 | 2026-11-24 | indirect | WebSearch | Spectacle bekommt OCR über Tesseract, Text in die Zwischenablage (Plasma 6.6) | docs/adr/0035-text-erkennen.md |
| https://invent.kde.org/plasma/spectacle/-/merge_requests/462 | 2026-11-24 | 2026-11-24 | indirect | WebSearch | MR „Add OCR functionality to Spectacle“, Tesseract-Engine | docs/adr/0035-text-erkennen.md |
| https://bugzilla.redhat.com/show_bug.cgi?id=2435519 | 2026-11-24 | 2026-11-24 | indirect | WebSearch | Spectacle bindet libtesseract; ohne Entwicklungspaket grau — Bibliotheksbindung ist zerbrechlich | docs/adr/0035-text-erkennen.md |
| https://man.archlinux.org/man/tesseract.1.en | 2026-11-24 | 2026-11-24 | indirect | WebSearch | Aufruf `tesseract FILE OUTPUTBASE`; `stdin`/`-` als Eingabe, `stdout`/`-` als Ausgabe (5.x) | docs/adr/0035-text-erkennen.md |
| https://gitlab.gnome.org/World/OpenPaperwork/paperwork/issues/735 | 2026-11-24 | 2026-11-24 | indirect | WebSearch | Flatpak-Bau mit eigener Tesseract-Kopie: Sprachdaten nur im Sandbox-tessdata | docs/adr/0035-text-erkennen.md |
| https://flathub.org/apps/xyz.rescribe.rescribe | 2026-11-24 | 2026-11-24 | indirect | WebSearch | OCR-Programm auf Flathub mit gebündeltem Tesseract | docs/adr/0035-text-erkennen.md |
| https://pkg.go.dev/github.com/danlock/gogosseract | 2026-11-24 | 2026-11-24 | indirect | WebSearch | gogosseract: Tesseract (nur LSTM) als WASM über wazero, reines Go ohne cgo; Sprachdaten per go:embed möglich | docs/adr/0035-text-erkennen.md |
| https://starlog.pages.dev/articles/developer-tools/danlock-gogosseract | 2026-11-24 | 2026-11-24 | indirect | WebSearch | Besprechung: etwa 6× langsamer als nativ, Fork für wazero-Verträglichkeit, letzte Pflege 2023/2025 unklar | docs/adr/0035-text-erkennen.md |
| https://github.com/tesseract-ocr/tessdata_fast | 2026-11-24 | 2026-11-24 | live | curl | `deu.traineddata` (1,5 MB) und `eng.traineddata` (4,1 MB), Stand 87416418 (2024-08-01), Lizenz Apache-2.0; nach `ocr/tessdata/` (Karte #242) | docs/adr/0035-text-erkennen.md |
| https://proxy.golang.org (github.com/danlock/gogosseract v0.0.11-0ad3421) | 2026-11-24 | 2026-11-24 | live | go get | Apache-2.0; WASM aus dem Fork von tesseract-wasm, nur LSTM; ab wazero 1.8 scheitert das WASM (`emscripten_stack_get_current`), 1.7.3 geht | docs/adr/0035-text-erkennen.md |


## Lizenzen der Teile im WASM von schnapp-ocr (24.11.2026, F-667, F-679)

| URL | Letzter Besuch | Erstbesuch | Status | Weg | Inhalt | Zieldatei |
|---|---|---|---|---|---|---|
| https://raw.githubusercontent.com/emscripten-core/emscripten/main/LICENSE | 2026-11-24 | 2026-11-24 | 200 | curl | Emscripten-Lizenz ungekürzt (MIT/UIUC), ersetzt den gekürzten Text | ocr/THIRD-PARTY-LICENSES/emscripten-LICENSE.txt |
| https://raw.githubusercontent.com/emscripten-core/emscripten/main/system/lib/libc/musl/COPYRIGHT | 2026-11-24 | 2026-11-24 | 200 | curl | musl-Vermerk (MIT) | ocr/THIRD-PARTY-LICENSES/musl-COPYRIGHT.txt |
| https://raw.githubusercontent.com/emscripten-core/emscripten/main/system/lib/{libcxx,libcxxabi,compiler-rt}/LICENSE.TXT | 2026-11-24 | 2026-11-24 | 200 | curl | LLVM-Texte (Apache-2.0 WITH LLVM-exception) | ocr/THIRD-PARTY-LICENSES/llvm-*.txt |
| https://raw.githubusercontent.com/pnggroup/libpng/v1.6.39/LICENSE | 2026-11-24 | 2026-11-24 | 200 | curl | libpng-Lizenz v2 | ocr/THIRD-PARTY-LICENSES/libpng-LICENSE.txt |
| https://raw.githubusercontent.com/madler/zlib/v1.2.13/LICENSE | 2026-11-24 | 2026-11-24 | 200 | curl | zlib-Lizenz | ocr/THIRD-PARTY-LICENSES/zlib-LICENSE.txt |
| https://www.ijg.org/files/jpegsrc.v9c.tar.gz | 2026-11-24 | 2026-11-24 | 200 | curl | README „LEGAL ISSUES“: Binärweitergabe verlangt den IJG-Satz in der Doku | ocr/THIRD-PARTY-LICENSES/ijg-libjpeg-README.txt |
| https://downloads.sourceforge.net/project/giflib/giflib-5.2.1.tar.gz | 2026-11-24 | 2026-11-24 | 404 | curl | Fehlschlag | — |
| https://storage.googleapis.com/webassembly/emscripten-ports/giflib-5.2.1.tar.gz | 2026-11-24 | 2026-11-24 | 200 | curl | Archiv des Emscripten-Ports: COPYING (MIT), openbsd-reallocarray.c (MIT) | ocr/THIRD-PARTY-LICENSES/giflib-COPYING.txt |

## CI: Sprünge, Schrift, Schwachstellen (24.11.2026, Karte #277, F-714, F-718, F-744)

| URL | Letzter Besuch | Erstbesuch | Status | Weg | Inhalt | Zieldatei |
|---|---|---|---|---|---|---|
| https://gitlab.archlinux.org/archlinux/packaging/packages/ttf-opensans/-/raw/main/PKGBUILD | 2026-11-24 | 2026-11-24 | 200 | curl | ttf-opensans 3.003 aus googlefonts/opensans Commit bd7e376…, Dateien fonts/ttf/*.ttf | .github/workflows/test.yml |
| https://raw.githubusercontent.com/googlefonts/opensans/bd7e37632246368c60fdcbd374dbf9bad11969b6/fonts/ttf/OpenSans-SemiBold.ttf | 2026-11-24 | 2026-11-24 | 200 | curl | SHA-256 4a413711…64ae, gleich der Arch-Datei, die die eingecheckten SVGs erzeugt hat | .github/workflows/test.yml |
| https://proxy.golang.org/golang.org/x/vuln/@latest | 2026-12-05 | 2026-11-24 | 200 | curl | govulncheck v1.10.0 (17.11.2026); 05.12. weiter v1.10.0 (Sprint-Abschluss 14) | .github/workflows/test.yml |
| https://proxy.golang.org/golang.org/x/image/@latest | 2026-11-24 | 2026-11-24 | 200 | curl | v0.48.0; dazu x/net v0.63.0, x/text v0.44.0, x/sys v0.50.0 über dieselbe Abfrage | go.mod |
| https://vuln.go.dev (über govulncheck) | 2026-11-24 | 2026-11-24 | 200 | govulncheck | x/image v0.26.0: GO-2026-4815, -4962, -5032, -5062, -5066 erreichbar (SFNT, TIFF), behoben ab v0.43.0 | docs/findings.md (F-744) |
| https://api.github.com/repos/Andiministrator/schnapp/actions/jobs/<id> | 2026-11-25 | 2026-11-24 | 200 | curl | Schritte eines CI-Jobs mit Ergebnis öffentlich; Job-Logs über die API nur mit Admin-Rechten (403) | knowledge/topics/lehren.md |
| https://github.com/Andiministrator/schnapp/commit/<sha>/checks/<job>/logs | 2026-11-25 | 2026-11-24 | 200 | Chrome (eigener Tab, danach geschlossen) | leitet auf eine Blob-Adresse mit dem vollen Job-Log; per JavaScript auf `--- FAIL` gefiltert (TestPruefeVieleStreifenUndPfeile 1,26 s) | knowledge/topics/lehren.md |
| https://raw.githubusercontent.com/tdewolff/canvas/master/LICENSE.md | 2026-11-25 | 2026-11-25 | 200 | curl | MIT, Copyright (c) 2015 Taco de Wolff; Strich-Algorithmen in Gio `internal/stroke` daraus übernommen | THIRD-PARTY-LICENSES/github.com-tdewolff-canvas-LICENSE.txt |
| https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax | 2026-11-25 | 2026-11-25 | 200 | curl (Kritiker C) | Shell ohne Angabe: `bash -e {0}`; mit `shell: bash`: `bash --noprofile --norc -eo pipefail {0}` | .github/workflows/test.yml |

## Suchanfragen

| Datum | Anfrage | Ergebnis |
|---|---|---|
| 2026-11-19 | Codeberg terms of use AI generated code projects not allowed 2026 | Verbot bestätigt |
| 2026-11-19 | Flathub policy AI generated applications submission requirements LLM | Offenlegungspflicht seit Okt. 2026 |
| 2026-11-19 | KWin X-KDE-DBUS-Restricted-Interfaces desktop file Exec path … | absoluter Exec-Pfad nötig |
| 2026-11-19 | "schnapp" screenshot tool linux github OR flathub OR AUR | kein gleichnamiges Werkzeug |
| 2026-11-21 | Gio gioui contributing patches mailing list sourcehut send-email | gio-patches auf lists.sr.ht, git send-email, --signoff Pflicht, GitHub-PR als Ersatz |
| 2026-11-21 | gioui.org latest release version 2026 | v0.10.3 aktuell (Newsletter Sept. 2026) |
| 2026-11-21 | gioui contribute AI generated code policy LLM patches Elias Naur | keine Gio-eigene KI-Regel gefunden |
| 2026-11-22 | Model Context Protocol specification latest protocol version 2026 stdio lifecycle initialize (nur modelcontextprotocol.io) | aktuelle Revision 2026-07-28 ohne initialize-Handshake |
| 2026-11-23 | Snagit logo icon design TechSmith 2024 | kein Designbeleg; Markenliste mit „S Icon“ in der Snagit-Hilfe 2024 |
| 2026-11-24 | Spectacle KDE text extraction OCR tesseract Plasma 6 | Spectacle OCR über Tesseract seit Plasma 6.6, Paketierungsfehler bei libtesseract |
| 2026-11-24 | tesseract command line stdin stdout | stdin/stdout bzw. „-“ als Ein- und Ausgabe (5.x) |
| 2026-11-24 | Flathub flatpak bundle tesseract OCR module traineddata extension | keine gemeinsame Flathub-Erweiterung; Apps bündeln Tesseract und Sprachdaten selbst |
| 2026-11-24 | tesseract wasm wazero Go pure Go OCR without cgo | gogosseract (WASM über wazero), sonst nur cgo-Bindungen |
| https://github.com/Andiministrator/schnapp/actions/runs/45633030206/job/139271014275 | 2026-11-25 | 2026-11-25 | live | Chrome (nur lesen, Tab zu) | Schritt „go test (Sprünge sichtbar)“: `TestEditorDickerStrichKleinerKastenWieRenderer` Strich 39,9 26 Pixel → F-798 | docs/findings.archive.md (F-798) |
| https://github.com/Andiministrator/schnapp/actions/runs/45641823984/job/139302221522 | 2026-11-25 | 2026-11-25 | live | Chrome (nur lesen, Tab zu) | Schritt `go test -race`: `TestPruefeVieleStreifenUndPfeile` 1,27 s gegen 1 s → F-802 | docs/findings.archive.md (F-802) |
| https://api.github.com/repos/Andiministrator/schnapp/commits/<sha>/check-runs, …/actions/jobs/<id> | 2026-11-25 | 2026-11-25 | live | curl | Job `wurzel` seit 24.11. rot im Race-Schritt (F-791), grün ab ae507ad | docs/findings.archive.md (F-791, F-798, F-802) |
| https://github.com/Andiministrator/schnapp/actions/runs/45653885547/job/139345267827 | 2026-11-25 | 2026-11-25 | live | Chrome (nur lesen, Tab zu) | Lauf #389 (e3d2f83): Fall „45 gefüllte runde Kästen knapp unter bereichGrenze“ 2,12 s gegen 2 s → F-812 | docs/findings.archive.md (F-812) |
| https://api.github.com/repos/Andiministrator/schnapp/commits/<sha>/check-runs | 2026-11-25 | 2026-11-25 | live | curl | Sprint 14: CI zu 1b5a821, 79ccec1, 40abebf, 3a06f3a grün (deef526/51238fc `wurzel` lief noch) | Übergabe Karte #1 |
| https://github.com/gioui/gio (git clone, pull/205/head, pull/204/head) | 2026-11-26 | 2026-11-26 | live | git (öffentlich, ohne Anmeldung) | Stand PR #205 (89882637) für die Nacharbeit nach Review Elias Naur; neuer Stand ef1cc53 | Karte #157 |
| https://api.github.com/repos/gioui/gio/pulls/205 | 2026-11-26 | 2026-11-26 | live | curl | Head-Zweig `Andiministrator:zwischenablage`; nach Andis Push Head ef1cc53 | Karte #157 |
| https://invent.kde.org/plasma/kwin/-/raw/master/src/plugins/colorpicker/colorpicker.cpp | 2026-11-29 | 2026-11-29 | live | curl | ColorPicker.pick: (u) 0xAARRGGBB, Cancelled, „in progress“, OpenGL nötig, keine Berechtigung | knowledge/sources/kwin-colorpicker.md, ADR-0054 |
| https://invent.kde.org/plasma/kwin/-/raw/master/src/plugins/colorpicker/colorpicker.h | 2026-11-29 | 2026-11-29 | live | curl | ColorPicker.pick: (u) 0xAARRGGBB, Cancelled, „in progress“, OpenGL nötig, keine Berechtigung | knowledge/sources/kwin-colorpicker.md, ADR-0054 |
| https://invent.kde.org/plasma/kwin/-/raw/v6.2.0/src/plugins/colorpicker/colorpicker.cpp | 2026-11-29 | 2026-11-29 | live | curl | nur .cpp abgerufen: keine Berechtigungsprüfung in v6.2.0 | knowledge/sources/kwin-colorpicker.md, ADR-0054 |
| https://invent.kde.org/plasma/kwin/-/raw/v6.5.0/src/plugins/colorpicker/colorpicker.cpp | 2026-11-29 | 2026-11-29 | live | curl | nur .cpp abgerufen: keine Berechtigungsprüfung in v6.5.0 | knowledge/sources/kwin-colorpicker.md, ADR-0054 |
| https://bugs.kde.org/show_bug.cgi?id=454974 (über Websuche „KWin org.kde.kwin.ColorPicker pick D-Bus return type“; dazu Bugs 387720, 518770 im Suchergebnis) | 2026-11-29 | 2026-11-29 | live | WebSearch | Antwort als (u) ARGB bestätigt | knowledge/sources/kwin-colorpicker.md |
| https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.Print.html | 2026-11-29 | 2026-11-29 | live | WebFetch (Sub-Agent) | Print-Portal v4: PreparePrint/Print-Signaturen, Optionen, page-setup in mm, Orientation mit Bindestrich, settings mit Unterstrich, token u | docs/adr/0057-drucken.md |
| https://raw.githubusercontent.com/KDE/xdg-desktop-portal-kde/master/src/print.cpp | 2026-11-29 | 2026-11-29 | live | curl (Kritiker) | Print an Drucker: lpr-Exit 0 wird OtherError (Code 2), Exit 1 Code 1; Inhalt des fd in QTemporaryFile; reverse_landscape im page-setup | docs/adr/0057-drucken.md (Nachtrag 1) |
| https://raw.githubusercontent.com/flatpak/xdg-desktop-portal/1.20.3/src/print.c | 2026-11-29 | 2026-11-29 | live | curl (Kritiker) | Frontend reicht den Code des Backends unverändert als Request.Response durch | docs/adr/0057-drucken.md (Nachtrag 1) |
| https://raw.githubusercontent.com/KDE/kio/master/src/filewidgets/kfilewidget.cpp, …/kdiroperator.cpp; https://raw.githubusercontent.com/KDE/xdg-desktop-portal-kde/master/src/filechooser.cpp | 2026-11-29 | 2026-11-29 | live | WebFetch (Kritiker) | Ordnerwahl liefert die URI mit Schrägstrich am Ende (appendSlashToPath) | docs/adr/0055-mehrere-aufnahmen-exportieren.md (Nach der Kritik) |
| https://paint.net/doc/latest/StatusBar.html (über Websuche „Paint.NET status bar selection size cursor position image size zoom“) | 2026-11-30 | 2026-11-30 | live | WebSearch | Statusleiste: links Hinweis, rechts Bildgröße, Zeigerort mit Einheit, Auswahl, Zoom; keine Farbe | docs/adr/0031-neue-oberflaeche-des-editors.md (Nachtrag 14) |
| https://docs.krita.org/Navigation (über Websuche „Krita status bar elements document size zoom rotation brush preset“) | 2026-11-30 | 2026-11-30 | live | WebSearch | Statusleiste: Auswahlmodus, Pinselvorgabe, Farbraum, Bildgröße, Zoom | docs/adr/0031-neue-oberflaeche-des-editors.md (Nachtrag 14) |
| https://gitlab.gnome.org/GNOME/gtk/-/raw/main/gdk/filetransferportal.c | 2026-12-02 | 2026-12-02 | Fehlschlag (HTTP 406) | WebFetch | — | — |
| https://raw.githubusercontent.com/GNOME/gtk/main/gdk/filetransferportal.c | 2026-12-02 | 2026-12-02 | live | WebFetch | MIME `application/vnd.portal.filetransfer` (alt `…files`), Schlüssel mit NUL, StartTransfer writable/autostop, AddFiles mit O_PATH in Stücken zu 16 | docs/adr/0061-ziehen-nach-aussen.md (Nachtrag 5) |
| Websuche „chromium wayland drop vnd.portal.filetransfer flatpak“ (bugzilla.mozilla.org 1786251, bugs.kde.org 490653, 482027, 484018, WebKit 212079) | 2026-12-02 | 2026-12-02 | live | WebSearch | Firefox liest die Portal-Übergabe seit 124; für Chromium kein Beleg — Echtprobe Andi bestätigt Gmail in Chrome/Vivaldi (Flatpak) | docs/adr/0061-ziehen-nach-aussen.md (Nachtrag 5) |
| https://api.github.com/repos/Andiministrator/schnapp/actions/runs?per_page=4 | 2026-12-02 | 2026-12-02 | live | curl | Stand der CI-Läufe nach den Pushes zu #320 (in Arbeit / erfolgreich) | — |
| https://api.github.com/repos/Andiministrator/schnapp/actions/runs?per_page=4 | 2026-12-03 | 2026-12-03 | live | curl | Stand der CI-Läufe zu #428 Teil d und #433 (0d4ceb16 erfolgreich, c49be06a läuft) | — |
| https://api.github.com/repos/Andiministrator/schnapp/actions/runs?per_page=3 | 2026-12-03 | 2026-12-03 | live | curl | Stand der CI-Läufe vor #424 (769cbc27, fed94039, 298222ac erfolgreich) | — |
| Websuche „browser support AVIF WebP JPEG XL 2026“ (web.dev/learn/images/avif, caniuse.com/jpeg-xl, hacks.mozilla.org Intent to Ship JPEG XL, modpagespeed.com avif-vs-webp-2026, corewebvitals.io) | 2026-12-05 | 2026-12-05 | live | WebSearch | WebP ~96 %, AVIF ~93–95 % (Baseline 2024), JPEG XL nur Safari, Firefox/Chrome auf dem Weg (Quellen widersprüchlich) | Karte Sprint 15 Exportformate |
| Websuche „GNOME Wayland org.gnome.Shell.Screenshot restricted portal layer-shell“ (gitlab.gnome.org gimp#7591, gnome-shell#3943, #4840, discourse.gnome.org) | 2026-12-05 | 2026-12-05 | live | WebSearch | Shell-API seit GNOME 41 nur intern; Weg ist org.freedesktop.portal.Screenshot; GNOME kennt kein wlr-layer-shell | Karte GNOME/Xfce |
| Websuche „Xfce Wayland session compositor labwc wlr-screencopy layer-shell“ (wiki.xfce.org/releng/wayland_roadmap, labwc.github.io/integration.html) | 2026-12-05 | 2026-12-05 | live | WebSearch | Xfce-Wayland läuft heute auf labwc (wlroots, layer-shell), Ziel ist xfwl4 (Smithay) | Karte GNOME/Xfce |
| https://invent.kde.org/plasma/kwin/-/raw/Plasma/6.5/src/plugins/screenshot/screenshot.cpp | 2026-12-05 | 2026-12-05 | live | WebFetch (Sub-Agent) | KWin 6.5: ohne ScreenShotIncludeCursor wird das Zeiger-Element der Szene exklusiv ausgeblendet, sonst mitgezeichnet; Bereich nutzt die größte Skala aller Ausgaben | docs/adr/0043-mauszeiger-mit-aufnehmen.md (Nachtrag 2), knowledge/topics/kwin-screenshot.md, Karte #451 |
| https://invent.kde.org/plasma/kwin/-/raw/master/src/plugins/screenshot/screenshotdbusinterface2.cpp | 2026-12-05 | 2026-12-05 | live | WebFetch (Sub-Agent) | include-cursor ohne Voreinstellung (fehlend = aus), alle Capture-Methoden lesen es gleich, Antwort meldet scale | Karte #451 |
| https://api.github.com/repos/Andiministrator/schnapp/actions/runs?head_sha=<SHA> (auch ?branch=main&per_page=…) | 2026-12-06 | 2026-12-05 | live | curl | CI auf main seit 03.12. (5b76fba9) rot, letzter grüner Lauf 5ee2a727 (F-1489); Lauf 47523698886 zu 1e490205 grün | docs/findings.archive.md F-1489 |
| https://api.github.com/repos/Andiministrator/schnapp/actions/runs/<id>/jobs | 2026-12-06 | 2026-12-05 | live | curl | scheiternder Schritt „go test (Sprünge sichtbar)“ im Job wurzel, Laufzeiten je Schritt | knowledge/topics/lehren.md |
| https://api.github.com/repos/Andiministrator/schnapp/check-runs/<Job-Id>/annotations | 2026-12-05 | 2026-12-05 | live | curl | Fehlschläge als `::error`-Annotation öffentlich lesbar (testsprung, f0e3b61a): llvmpipe-Farbstufe, unerlaubter Sprung, rsvg-Ersatzschrift | knowledge/topics/lehren.md |
| Websuche „KWin ScreenShot2 include-cursor pointer missing screenshot Wayland bug spectacle“ und „spectacle include mouse pointer not working KDE Plasma 6 bug“ (bugs.kde.org 491591, 490528, 499819, 515009, 445859) | 2026-12-05 | 2026-12-05 | live | WebSearch | kein Fehlerbericht, der genau CaptureScreen mit include-cursor unter 6.8 trifft; verwandte Fälle (vergrößerter Zeiger, Effekt „Zeiger ausblenden“) | Karte #451 |
| Websuche „pure Go WebP encoder lossless VP8L no cgo library“ (pkg.go.dev: lEx0/gowebp, deepteams/webp, HugoSmits86/nativewebp, linzeyan/webp-go, go-images/webp, SeriousBug/webp-go-pure; tjbrains/gowebp mit cgo) | 2026-12-05 | 2026-12-05 | live | WebSearch | mehrere Kodierer in reinem Go für verlustfreies WebP (VP8L); deepteams/webp nennt auch verlustbehaftet (VP8); Reife, Lizenz und Tests ungeprüft | ADR-0068, Karte #456 |
| Websuche „AVIF encoder Go wazero WASM libavif pure Go“ (github.com/gen2brain/avif, manael.org/x/image, Kagami/go-avif mit cgo, yklcs/wasmimg) | 2026-12-05 | 2026-12-05 | live | WebSearch | AVIF-Kodierer ohne cgo nur über WASM (gen2brain/avif: libavif+aom unter wazero, Build-Tag nodynamic); reines Go noch unfertig | ADR-0068, Karte #456 |
| https://proxy.golang.org (Module github.com/deepteams/webp v1.2.9, github.com/HugoSmits86/nativewebp v1.3.0, github.com/lEx0/gowebp Pseudo-Version) | 2026-12-06 | 2026-12-06 | live | go mod download | Lizenz MIT (beide), keine Abhängigkeiten bei deepteams, eigene Tests und Fuzz grün, Messung 4K verlustfrei 0,94 s / 67 % PNG (deepteams) gegen 2,4 s / 75 % (nativewebp), Ausgabe von x/image/webp gelesen | ADR-0068 Nachtrag 1, Karte #479 |
| Websuche „scrolling screenshot Wayland KDE Spectacle long page capture stitch“ (bugs.kde.org 450719, 491575, 193201; linuxlinks.com wayscrollshot; github.com/jbonney/scrollshot) | 2026-12-06 | 2026-12-06 | live | WebSearch | Spectacle hat keine Scroll-Aufnahme (KDE-Bug 450719 offen); wayscrollshot (MIT) nimmt unter KDE über die KWin-Screenshot-Schnittstelle auf und setzt aufeinanderfolgende Bilder über Überlappung zusammen; scrollshot rollt selbst, nur wlroots; Browser haben eigene Ganzseiten-Aufnahmen | Karte #488 |
| Websuche „Flameshot scrolling capture Wayland automatic scroll stitching implementation“ | 2026-12-06 | 2026-12-06 | live | WebSearch | Flameshot ohne Scroll-Aufnahme; wayscrollshot bestimmt den Versatz über mehrere schmale Bänder, alternativ Spaltenproben | Karte #488 |
| https://api.github.com/repos/Andiministrator/schnapp/releases | 2026-12-06 | 2026-12-06 | live | curl | nur v0.7.0 als Release-Seite (Pre-release), v0.8.0 ohne Seite; Text von v0.7.0 als Vorlage für die Notizen zu v0.9.0 | tmp/release/v0.9.0.md |
| https://github.com/NixOS/nixpkgs (Zweig nixos-26.11, Stand dd3cfcaf; über nix eval/flake.lock aus dem Container nixos/nix) | 2026-12-06 | 2026-12-06 | live | nix | go und go_1_27 = 1.27.4 (passt zu go.mod), tesseract 5.5.4 mit enableLanguages | ADR-0070, flake.lock |
| https://channels.nixos.org/nixpkgs-unstable/nixexprs.tar.zst | 2026-12-06 | 2026-12-06 | live | nix shell nixpkgs#file | nur für das Werkzeug file im Container (Bindung der Programme prüfen) | — |
| https://hub.docker.com: nixos/nix:latest (sha256:746280551ddc…), debian:stable, ubuntu:latest, fedora:latest, archlinux:latest | 2026-12-06 | 2026-12-06 | live | docker pull | Container für Flake-Prüfung (Digest in der CI fest) und Paketprüfung; Paketnamen der Bibliotheken, tesseract-Sprachpakete und Klangthema in Debian 13, Fedora, Arch nachgesehen | ADR-0070, ADR-0071, packaging/nfpm.yaml |
| https://proxy.golang.org/github.com/goreleaser/nfpm/v2/@latest (dann go install …@v2.49.0) | 2026-12-06 | 2026-12-06 | live | curl, go install | nfpm v2.49.0 vom 12.11.2026; Quellen gelesen: ArchLinux-Overrides ohne optdepends (recommends und suggests werden zu optdepend), src ohne Umgebungsvariablen | ADR-0071, packaging/ |
| https://github.com/Andiministrator/schnapp/archive/refs/tags/v0.9.0.tar.gz | 2026-12-06 | 2026-12-06 | 200 | curl | sha256 5922823f…eb63 für das PKGBUILD; Baum mit Wurzel schnapp-0.9.0/ | packaging/aur/PKGBUILD |
| https://go.dev/dl/?mode=json&include=all, https://go.dev/dl/go1.27.4.linux-amd64.tar.gz | 2026-12-06 | 2026-12-06 | live | curl | SHA-256 des offiziellen Archivs 7226736c…4840; Archiv für den AppImage-Bau | packaging/appimage/bauen.sh |
| https://api.github.com/repos/AppImage/appimagetool/releases, …/AppImage/type2-runtime/releases; Downloads appimagetool 1.9.1 und runtime-x86_64 20251108 | 2026-12-06 | 2026-12-06 | live | curl | appimagetool 1.9.1 (18.11.2025), type2-runtime 20251108; nur Signaturen, keine Prüfsummen veröffentlicht (SHA-256 beim Laden festgehalten); appimagetool nicht ausgeführt (Auto-Modus lehnte ab), stattdessen mksquashfs + Laufzeit | ADR-0072 |
| https://dl.flathub.org/repo/flathub.flatpakrepo (dazu Laufzeiten org.freedesktop.Platform/Sdk//26.08 und Sdk.Extension.golang//26.08) | 2026-12-06 | 2026-12-06 | live | flatpak im Container | Freedesktop 25.08 und 26.08, golang-Erweiterung bis 26.08; Bauprobe mit 26.08 gelungen | docs/flatpak-hinweise.md |
| https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.RemoteDesktop.html | 2026-12-06 | 2026-12-06 | 200 | web-fetch-Agent | Version 2; types 1/2/4; NotifyPointerAxis(Discrete), Absolute braucht Stream; persist_mode, restore_token einmalig; ConnectToEIS | ADR-0073, topics/scroll-aufnahme.md |
| https://github.com/jswysnemc/wayscrollshot (README) | 2026-12-06 | 2026-12-06 | 200 | web-fetch-Agent | rollt nicht selbst; KDE über KWin; Ende nach 2 s Leerlauf; Band-Abgleich mit festen Kopf/Fuß/Seitenleisten; MIT | ADR-0073 |
| Websuchen „xdg-desktop-portal RemoteDesktop NotifyPointerAxis persist_mode restore_token“, „xdg-desktop-portal-kde RemoteDesktop restore token persistence Plasma 6“, „wayscrollshot scrolling screenshot KDE“ (bugs.kde.org 480235, 490988, 480432, 517454, 479013; groups.google.com tigervnc-users; linuxlinks.com) | 2026-12-06 | 2026-12-06 | live | WebSearch | Persistenz-Fehler unter KDE teils behoben, teils offen; wayscrollshot unterstützt KDE über KWin | ADR-0073 |
| https://api.github.com/repos/AppImage/type2-runtime/releases/tags/20251108, …/commits?path=signing-pubkey.asc, raw.githubusercontent.com/AppImage/type2-runtime/{177b3204,dd6cebed}/signing-pubkey.asc, Release-Anhänge runtime-x86_64.sig und signing-pubkey.asc | 2026-12-06 | 2026-12-06 | 200 | curl | Schlüssel seit 05.05.2024 unverändert, gleich Release-Anhang; Signatur 119 Byte | ADR-0074, topics/pakete.md |
| https://api.github.com/repos/actions/{upload,download}-artifact/releases/latest und git/ref/tags | 2026-12-06 | 2026-12-06 | 200 | curl | upload-artifact v7.0.2 cf430e03, download-artifact v8.0.2 9000827c | ADR-0074 |
| Websuchen „nixpkgs policy AI-generated code contributions 2026“, „Debian general resolution AI generated code packages policy 2026“, „Fedora AI-assisted contributions policy package review sponsor new packager“, „Arch Linux AUR rules AI generated PKGBUILD policy 2026“ (discourse.nixos.org, debian.org/vote/2026/vote_002, phoronix, helpnetsecurity, docs.fedoraproject.org council/policy/ai-contribution-policy, lists.archlinux.org) | 2026-12-07 | 2026-12-07 | live | WebSearch | nixpkgs: Offenlegung, menschliche Kommunikation; Debian: kein Verbot; Fedora: erlaubt mit Assisted-by; AUR: keine Regel | topics/plattformen-und-ki-regeln.md |
| https://wiki.archlinux.org/title/{AUR_submission_guidelines,Arch_User_Repository,Go_package_guidelines} | 2026-12-07 | 2026-12-07 | Anubis „Access Denied“ | web-fetch-Agent | nicht lesbar; Ersatz: Paket arch-wiki-docs | — |
| https://geo.mirror.pkgbuild.com/extra/os/x86_64/arch-wiki-docs-20261101-1-any.pkg.tar.zst (en/AUR_submission_guidelines.html, en/Arch_package_guidelines.html) | 2026-12-07 | 2026-12-07 | 200 | curl | AUR: keine KI-Regel, Maintainer-Kopfzeile, .SRCINFO Pflicht, nur master, LICENSE/REUSE.toml empfohlen (0BSD); Seite Stand 27.10.2026 | ADR-0075 Nachtrag 1, topics/plattformen-und-ki-regeln.md |
| https://aur.archlinux.org/rpc/v5/search/schnapp?by=name, …/info?arg[]=schnapp, https://archlinux.org/packages/search/json/?name=schnapp | 2026-12-07 | 2026-12-07 | 200 | curl | Name schnapp im AUR und in den offiziellen Repos frei | Karte #512 |
| https://gitlab.archlinux.org/archlinux/packaging/packages/go-yq/-/raw/main/{LICENSE,REUSE.toml,LICENSES/0BSD.txt} und API repository/tree | 2026-12-07 | 2026-12-07 | 200 | curl | Arch-0BSD-Text und REUSE-Vorlage; LICENSES/0BSD.txt ist dort ein Symlink auf LICENSE | packaging/aur/ |
| https://raw.githubusercontent.com/NixOS/nixpkgs/master/{CONTRIBUTING.md,pkgs/README.md,pkgs/by-name/README.md,pkgs/top-level/all-packages.nix,pkgs/development/compilers/go/1.27.nix,pkgs/applications/graphics/tesseract/default.nix}; api.github.com/repos/NixOS/nixpkgs/commits/master; github.com/NixOS/nixpkgs/archive/2545483f….tar.gz; api.github.com/users/Andiministrator | 2026-12-07 | 2026-12-07 | 200 | curl | AI-Policy: Assisted-by-Trailer Pflicht, kein LLM-Text in PR/Rumpf; Upstream-Einreichung „consider waiting“; go = 1.27.4; tesseract.override enableLanguages; GitHub-Id 355946 | ADR-0075 Nachtrag 2, packaging/nixpkgs/ |
| https://docs.fedoraproject.org/en-US/council/policy/ai-contribution-policy/ | 2026-12-07 | 2026-12-07 | 200 | curl | v1.0, Last review 2025-10-24: MAY nutzen, MUST offenlegen bei unveränderter Übernahme, Assisted-by empfohlen | ADR-0075 Nachtrag 3, topics/plattformen-und-ki-regeln.md |
| https://docs.pagure.org/copr.copr/user_documentation.html (404), https://docs.copr.fedorainfracloud.org/user_documentation.html | 2026-12-07 | 2026-12-07 | 404 / 200 | curl | SCM-Quellen, Methoden rpkg/tito/make srpm (.copr/Makefile, Netz erlaubt, root im Chroot), Webhooks und Tag-Bauten | ADR-0075 Nachtrag 3 |
| Container fedora:latest (45), fedora:44, fedora:rawhide (46), quay.io/centos/centos:stream9/stream10 — dnf repoquery golang | 2026-12-07 | 2026-12-07 | — | docker | golang 1.27.4 in F45, Rawhide, Stream 9/10; 1.26.11 in F44 | packaging/copr/schnapp.spec |
| WebSearch „Fedora COPR login requires FPCA signed“ (Treffer pagure.io fedora-infrastructure #9771, #11752; Bugzilla 2217953) | 2026-12-07 | 2026-12-07 | — | WebSearch | kein Beleg, dass COPR das FPCA verlangt; Anlegen eines Projekts ging ohne | Karte #513 |
| WebSearch „id.fedoraproject.org login pam 401 Unauthorized OTP“ (Treffer docs.fedoraproject.org infra 2-factor, fedoraproject.org/wiki/Infrastructure_Two_Factor_Auth, pagure #12239) | 2026-12-07 | 2026-12-07 | — | WebSearch | 401 kommt nach Fehlversuchen; OTP im eigenen Feld oder an das Passwort angehängt | Karte #513 |
| https://copr.fedorainfracloud.org/api_3/build/11446680, …/build-chroot/list?build_id=11446680 | 2026-12-07 | 2026-12-07 | 200 | curl | erster COPR-Bau v0.10.0, alle fünf Chroots succeeded | ADR-0075 Nachtrag 3 Punkt 6 |
| https://aur.archlinux.org/register | 2026-12-07 | 2026-12-07 | 503 | Browser des Maintainers (Bildschirmfoto) | „New account registration is temporarily closed“ wegen automatisierter Kontoanlagen, keine manuelle Warteschlange; Öffnung wird auf aur-general und in den Arch-News angekündigt | ADR-0075 Nachtrag 1 Punkt 5, Karte #512 |
| Container quay.io/centos/centos:stream10, docker.io/library/almalinux:9 und :10, docker.io/library/rockylinux:9 — `dnf copr enable andiministrator/schnapp`, `dnf install schnapp` | 2026-12-07 | 2026-12-07 | — | docker | überall installiert und gestartet (0.10.0), auch ohne EPEL; nur dnf-plugins-core nötig | README (COPR), ADR-0075 Nachtrag 3 Punkt 6 |
| WebSearch „CachyOS request new package to cachyos repository“ (Treffer wiki.cachyos.org/support/submitting_package_requests, github.com/CachyOS/distribution/issues, discuss.cachyos.org Kategorie Feedback → Repository, github.com/CachyOS/CachyOS-PKGBUILDS) | 2026-12-07 | 2026-12-07 | — | WebSearch | Paketwunsch über das Issue-Tracker-Repo `distribution` oder das Forum; PKGBUILDs per Fork + PR nach den Arch-Regeln; kein Versprechen auf Aufnahme | Frage Andi 07.12. (Octopi) |
| WebSearch „Arch Linux AUR package moved to extra repository package maintainer adopt“ (Treffer wiki.archlinux.org/title/AUR, lists.archlinux.org aur-requests) | 2026-12-07 | 2026-12-07 | — | WebSearch | Ein Arch-Package-Maintainer übernimmt ein AUR-Paket nach [extra], wenn es beliebt ist (Stimmen), die Lizenz passt und es gut gepackt ist; selbst beantragen geht nicht | Frage Andi 07.12. |
| WebSearch „Linux Mint Software Manager Flathub enabled by default flatpak“ (Treffer itsfoss.com Update Manager, omgubuntu.co.uk 2024/06 unverified flatpaks, fosslinux.com) | 2026-12-07 | 2026-12-07 | — | WebSearch | Mints Anwendungsverwaltung zeigt deb aus Ubuntu/Mint und Flatpaks von Flathub; seit Mint 22 nur verifizierte Flatpaks; Ausgangsstand der Quellen 2022–2024 | Frage Andi 07.12. |
| Kritik 08.12. K-4: WebSearch/WebFetch zu CachyOS (Changelog 26.04 Shelly statt Octopi, 26.06 paru entfernt; wiki.cachyos.org Paketwunsch-Seite 404 beim Direktabruf), raw.githubusercontent.com/CachyOS/CachyOS-PKGBUILDS README (gelesen), Arch Package Maintainer guidelines (ArchWiki gesperrt, Suchtreffer), Manjaro-Wiki/-Forum Pamac Drittanbieter (Suchtreffer), omgubuntu/itsfoss/linuxiac zu Mint (Suchtreffer) | 2026-12-08 | 2026-12-08 | 200/404 | WebSearch, WebFetch (Sub-Agent) | die drei Einträge vom 07.12. waren nur Suchtreffer; Abschnitt in pakete.md nachbelegt | knowledge/topics/pakete.md |
| api.github.com/repos/aligndottech/align-cli (Metadaten, Dateibaum), raw.githubusercontent.com/aligndottech/align-cli/main/{README.md, docs/telemetry.md, docs/local-mode.md, install.sh, package.json, SECURITY.md} (gelesen, nichts ausgeführt) | 2026-12-09 | 2026-12-09 | 200 | curl | Werkzeug „align“ (MIT, TypeScript): laut eigener Doku Nutzungszählung standardmäßig an (abschaltbar mit `align telemetry off` oder `DO_NOT_TRACK`), lokaler Modus mit SQLite und Embedding-Modell von huggingface.co, `align check` gibt die geplante Änderung an den eingestellten KI-Anbieter, Installation per Skript oder npm. Für Schnapp kein Einsatz geplant | Hinweis auf ein Werkzeug zur Prüfung von Agenten-Änderungen gegen ADRs |
| archlinux.org/feeds/news/ (gelesen: „Active AUR malicious packages incident“ 12.06.2026, „Delays in onboarding“ 08.12.2026 betrifft GitLab), aur.archlinux.org/register (hinter Anubis, ohne Browser nicht lesbar); WebSearch zu AUR-Registrierung (Treffer theregister.com 15.06.2026, itsfoss.com, linuxiac.com, lwn.net „AURpocalypse“, lists.archlinux.org aur-general „AUR registration disabled“ und „Re:“ 13.07.2026, omid.dev 10.08.2026, GitHub-Issues anderer Projekte Nov./Dez. 2026) | 2026-12-09 | 2026-12-09 | 200 | curl, WebSearch | Registrierung seit Mitte Juni 2026 wegen Malware-Übernahmen gesperrt, laut aur-general am 13.07. kurz wieder offen, danach erneut zu; Berichte bis Anfang Dezember: weiter zu, kein Termin, Wiedereröffnung wird auf aur-general und in den Arch-News angekündigt. „Übernahme verwaister Pakete seit 30.07. abgeschaltet“ (KI-Übersicht) nicht an einer Primärquelle belegt | Frage Andi 09.12. (AUR-Konto, Karte #512) |
| api.github.com/repos/gioui/gio/pulls/204 (+ /reviews, /comments, /commits, issues/204/comments), github.com/gioui/gio.git (Klon nach tmp/s18/gio157/gio) | 2026-12-09 | 2026-12-09 | 200 | curl, git | Review Elias 26.11.: preferred_buffer_scale (wl_compositor v6) statt Ausgabe-Verfolgung, fracScale in 1/120, s<=0 weg; Gio main 140e82ce | Karte #157 (PR #204 umbauen) |
| api.github.com/repos/gioui/gio/pulls/204 und /205, issues/204/comments, issues/205/comments (gelesen), issues/comments/7564743199 (eigener Kommentar zurückgelesen); proxy.golang.org/golang.org/x/vuln/@latest | 2026-12-09 | 2026-12-09 | 200 | curl | Elias Naur bat in #205: „Please leave out Co-Authored-By trailers and mention of tooling use.“ Schnapp ist in #204/#205 nicht mit Namen genannt (nur „a screenshot tool“); Antwort zu #204 ohne Werkzeug-Erwähnung gepostet; govulncheck neueste v1.10.0 | Karte #157, F-375, Abschluss Sprint 18 |
| github.com/Andiministrator/schnapp/archive/refs/tags/v0.12.0.tar.gz; api.github.com/repos/Andiministrator/schnapp/{actions/runs?head_sha=…, actions/runs/<id>/jobs, check-runs/<id>/annotations, releases, git/ref/tags/v0.10.0…v0.12.0}; api.github.com/repos/actions/{checkout,setup-go,download-artifact,upload-artifact}/releases/latest; proxy.golang.org (go list -m -u golang.org/x/image golang.org/x/sys github.com/godbus/dbus/v5); copr.fedorainfracloud.org/api_3/build/11466054 und /build-chroot/list/?build_id=11466054 | 2026-12-09 | 2026-12-10 | 200 | curl, go list | Tarball sha256 9911b7bd…4773f (= PKGBUILD); CI 2f0d26ef, 38c1fed1, 189a9ff0 grün, af3fd1f3 rot (Mutanten-Muster NA25, behoben 2f0d26ef); Release v0.12.0 veröffentlicht (Pre-release, 5 Anhänge), Tag leichtgewichtig (v0.10.0/v0.11.0 annotiert); Actions-Pins aktuell; x/image v0.49.0, x/sys v0.51.0 verfügbar; COPR-Bau 0.12.0-1 in fünf Chroots succeeded | Abschluss Sprint 18, Tag v0.12.0 |
| flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.Screenshot.html, …/doc-org.freedesktop.impl.portal.Screenshot.html, …/doc-org.freedesktop.portal.Request.html | 2026-12-10 | 2026-12-10 | 200 | WebFetch (Sub-Agent) | Screenshot v3: Optionen handle_token, modal, interactive (v2), target (v3: 1 Bildschirm, 2 Fenster, 4 Bereich, 8 aktives Fenster); Ergebnis uri; impl-Option permission_store_checked; Request-Pfad /org/freedesktop/portal/desktop/request/SENDER/TOKEN, Response 0/1/2; zu Eigentum und Löschen der Datei keine Aussage | docs/adr/0079-aufnahme-ueber-das-portal.md |
| raw.githubusercontent.com/GNOME/xdg-desktop-portal-gnome/main/src/screenshot.c und …/screenshotdialog.c (gitlab.gnome.org raw: HTTP 406) | 2026-12-10 | 2026-12-10 | 200 (GitLab 406) | WebFetch (Sub-Agent) | GNOME-Backend meldet Version 2 (kein target); interactive=true → org.gnome.Shell.Screenshot.InteractiveScreenshot; sonst Dialog „Share this screenshot with %s?“, übersprungen bei permission_store_checked; Shell-Aufrufe Screenshot/ScreenshotWindow/ScreenshotArea mit Dateiname „Screenshot“ | docs/adr/0079-aufnahme-ueber-das-portal.md |
| invent.kde.org/plasma/xdg-desktop-portal-kde/-/raw/master/src/screenshot.cpp und …/screenshotdialog.cpp | 2026-12-10 | 2026-12-10 | 200 | WebFetch (Sub-Agent) | KDE-Backend: nicht interaktiv still über KWin ScreenShot3 CaptureWorkspace, interaktiv eigener Dialog (Full Screen, Current Screen, Active Window); speichert <Bilderordner>/Screenshot_yyyyMMdd_hhmmss.png; keine Berechtigungsprüfung; PickColor über KWin /ColorPicker | docs/adr/0079-aufnahme-ueber-das-portal.md |
| raw.githubusercontent.com/flatpak/xdg-desktop-portal/main/src/screenshot.c, github.com/flatpak/xdg-desktop-portal/blob/main/src/screenshot.c, …/tree/main/src, raw …/src/xdp-screenshot.c | 2026-12-10 | 2026-12-10 | Fehlschlag (HTTP 404) | WebFetch (Sub-Agent) | Frontend-Quelle nicht gefunden; Berechtigungsprüfung für Programme ohne Flatpak offen | — |
| Websuchen „xdg-desktop-portal Screenshot interactive uri GNOME saves file location“, „xdg-desktop-portal-gnome screenshot permission store GNOME 46“, „gnome-shell screenshot.js _resolveRelativeFilename Pictures“ (gitlab.gnome.org gnome-shell#2091, #5549; mail.gnome.org commits-list 2022-08; github.com/flameshot-org/flameshot#4463; bugzilla.redhat.com 2188685; sources.debian.org org.gnome.Shell.Screenshot.xml) | 2026-12-10 | 2026-12-10 | live | WebSearch | Screenshot-Portal v2 seit xdg-desktop-portal 1.15 mit Berechtigung „screenshot“ (GNOME-Einstellungen verwalten sie); relativer Dateiname der Shell landet im Bilderordner, sonst Home | docs/adr/0079-aufnahme-ueber-das-portal.md |
| wayland.app/protocols/ext-image-copy-capture-v1 (abgeschnitten bei 39936 von 51304 Zeichen), …/ext-image-capture-source-v1, …/wlr-screencopy-unstable-v1, …/wlr-layer-shell-unstable-v1, …/xdg-output-unstable-v1; …/ext-foreign-toplevel-image-capture-source-manager-v1 (404); gitlab.freedesktop.org …/staging/ext-image-copy-capture/…xml und …/ext-image-capture-source/…xml (Bot-Sperre Anubis) | 2026-12-10 | 2026-12-10 | 200 (404, Sperre) | WebFetch (Sub-Agent) | Opcodes und Ablauf von ext-image-copy-capture-v1 und wlr-screencopy (v3, deprecated); Unterstützung: ext bei COSMIC, Hyprland, Labwc, Sway, river u. a., nicht niri/Wayfire/KWin/Mutter; screencopy bei Sway, Hyprland, Labwc, niri, Wayfire, river, nicht COSMIC/KWin/Mutter; layer-shell überall außer Mutter/Weston | docs/adr/0080-aufnahme-ueber-wayland-protokolle.md |
| raw.githubusercontent.com/swaywm/wlr-protocols/master/unstable/wlr-screencopy-unstable-v1.xml; gitlab.freedesktop.org …/wlr-screencopy-unstable-v1.xml (Bot-Sperre Anubis) | 2026-12-10 | 2026-12-10 | 200 (Sperre) | WebFetch (Sub-Agent) | Opcodes von zwlr_screencopy_manager_v1 (capture_output, capture_output_region, destroy) und zwlr_screencopy_frame_v1 (copy, destroy, copy_with_damage; Ereignisse buffer, flags, ready, failed, damage, linux_dmabuf, buffer_done), flags y_invert = 1; ext-Protokolle aus /usr/share/wayland-protocols/staging (wayland-protocols der Distribution) | internal/capture/wlroots.go, docs/adr/0080-aufnahme-ueber-wayland-protokolle.md |
