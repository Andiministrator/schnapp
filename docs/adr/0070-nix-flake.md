# ADR-0070: Nix-Flake im Repo als erstes Paket

## Status
Akzeptiert (Claude Opus 5.5, 06.12.2026, Karte #465 in Sprint 16; Wunsch von Andi am 05.12.2026: „zuerst ein fertiges
NixOS-Paket“; Vorgaben vom 05.12.2026 der Sitzung, die die NixOS-Konfiguration des Zielrechners pflegt;
„arbeite selbstständig und ziehe selbstständig karten“, Andi 06.12.2026). Ergänzt ADR-0006 (Versionierung), ADR-0007
Nachtrag 3 (Aufnahme-Berechtigung bis Plasma 6.7), ADR-0015 (gepatchtes Gio), ADR-0017 (Desktop-Datei) und ADR-0035
Nachtrag 1 (schnapp-ocr).

## Kontext
Schnapp soll auf einem NixOS-Rechner über die Systemkonfiguration installiert werden, nicht per `install.sh` ins
Home. Die Konfiguration bindet Fremdprojekte als Flake-Eingabe ein. Vorgaben der Gegenseite: Eingabe fest auf einen
Tag oder Commit, `inputs.nixpkgs` folgefähig (nixos-26.11), `packages.x86_64-linux.default` genügt (kein Modul, kein
Home-Manager), Desktop-Datei und Symbol im Paket, `schnapp-ocr` in `$out/bin`, tesseract mit Deutsch und Englisch,
Desktop-Datei mit `X-KDE-DBUS-Restricted-Interfaces=org.kde.KWin.ScreenShot2`.

Die naheliegende Art, tesseract mitzugeben, ist `makeWrapper` um `schnapp` mit erweitertem `PATH`. Das bricht die
Aufnahme unter Plasma 6.7 und älter: KWin löst den Pfad des aufrufenden Programms auf und vergleicht ihn mit `Exec=`
der Desktop-Datei (`knowledge/topics/kwin-screenshot.md`). Mit Wrapper läuft `.schnapp-wrapped`, `Exec=` nennt den
Wrapper; beides passt nicht zusammen, und zeigte `Exec=` auf `.schnapp-wrapped`, fehlte beim Start aus dem Menü der
`PATH` des Wrappers.

## Entscheidung
1. **`flake.nix` und `flake.lock` in der Wurzel.** Eingabe `nixpkgs` = `github:NixOS/nixpkgs/nixos-26.11` (Go 1.27.4,
   passt zu `go.mod`); Verbraucher setzen `inputs.schnapp.inputs.nixpkgs.follows`. Ausgaben nur für `x86_64-linux`
   (nur dort geprüft): `packages.default` (= `schnapp`), `packages.schnapp-ocr`, `apps.default`, `checks.rauch`,
   `formatter`. Kein NixOS-Modul, keine Einstellungen über Nix.
2. **Zwei `buildGoModule`:** `schnapp` aus `cmd/schnapp` mit Tags `novulkan,nox11`, cgo gegen `wayland`, `libGL`
   (EGL) und `libxkbcommon`; `schnapp-ocr` aus `ocr/` ohne cgo. Je Modul ein eigener `vendorHash`. Quellen über
   `lib.fileset` auf die Bau-Dateien beschränkt (kein `tmp/`, keine Board-Dateien). `doCheck = false`: die Tests
   brauchen D-Bus, Schriften und Werkzeuge der CI und laufen dort.
3. **tesseract per `-ldflags -X`, kein Wrapper.** Neue Variable `internal/ocr.paketTesseract` (leer im Normalbau). Die
   Suche nimmt erst tesseract im `PATH`, dann das des Pakets, dann `schnapp-ocr` neben dem Programm, dann im `PATH`.
   Im Flake: `pkgs.tesseract.override { enableLanguages = [ "deu" "eng" ]; }`. So läuft `$out/bin/schnapp` selbst,
   und `Exec=` der Desktop-Datei nennt genau diesen Pfad.
4. **Versionsangabe:** `basis` ist die letzte Freigabe; zwischen zwei Releases trägt das Paket
   `<basis>+git.<Kurzhash>` (ohne Commit `+git.dirty`), wie `install.sh` mit `git describe` keinen Tag vortäuscht. Im
   Release-Commit `basis` auf die Tag-Version und `freigabe = true`; im ersten Commit danach `freigabe = false`
   (Schritt in `docs/qa/sprint-abschluss.md`). Der erste Tag mit Flake ist der nach v0.9.0 (v0.10.0); bis dahin bindet die
   Gegenseite einen Commit.
5. **Desktop-Datei und Symbol** entstehen aus `data/schnapp.desktop.in` (Kommentare vor `[Desktop Entry]` entfallen,
   `@EXEC@` → `$out/bin/schnapp`) und `brand/logo/svg/schnapp-symbol-dunkel.svg` wie bei `install.sh`. Das Kürzel
   **Druck** für „Bereich aufnehmen“ steht in der Desktop-Datei (`X-KDE-Shortcuts=Print`).
6. **Auslösegeräusch:** bleibt beim System. Abspielprogramm (`canberra-gtk-play`, `pw-play`, `paplay`) und Klangthema
   mit `camera-shutter` kommen aus der Systemkonfiguration; fehlen sie, bleibt Schnapp still (ADR-0066). Ein
   mitgeliefertes `pw-play` könnte nicht zur PipeWire-Version des Systems passen.
7. **Prüfung:** `checks.rauch` startet beide Programme mit `--version`, prüft `Exec=` und die Restricted-Zeile der
   Desktop-Datei, das Symbol, die Sprachen deu/eng des mitgegebenen tesseract und dessen Pfad im Programm. Die CI
   fährt `nix flake check` im Container `nixos/nix` (fest per Digest, keine Fremd-Action, Job `nix`); ein geänderter
   `go.sum` ohne neuen `vendorHash` fällt dort auf („hash mismatch“, der `got:`-Wert ist der neue Hash). Die
   Echtprobe unter Plasma auf NixOS macht Andi.
8. **nixpkgs** folgt später als eigene Einreichung (Karte #465, zweiter Teil); sie braucht einen Tag mit Flake und eine
   Prüfung durch nixpkgs-Betreuer, die Schnapp nicht steuert.

## Folgen
- Ein Rechner mit NixOS installiert Schnapp ohne `install.sh` und ohne Go; Plasma 6.7 und älter erlauben die Aufnahme,
  weil `Exec=` auf das laufende Programm zeigt.
- Jede Änderung an `go.mod`/`go.sum` eines der beiden Module braucht einen neuen `vendorHash`; die CI meldet es.
- Bei jedem Release ein Schritt mehr (Punkt 4).
- Andere Architekturen (aarch64-linux) bleiben außen vor, bis sie jemand prüft.

## Nachtrag 1 (09.12.2026, Karte #543): Entwicklungsumgebung `devShells.default`

Anlass: Schnapp soll auf einem Rechner mit NixOS weiterentwickelt werden (Andi 09.12.2026). NixOS kennt keine
`-dev`-Pakete; ohne Umgebung fehlen dort die cgo-Bibliotheken und die Werkzeuge der Tests.

1. **`devShells.x86_64-linux.default`** über `pkgs.mkShell`: `inputsFrom = [ schnapp ]` bringt Go, pkg-config,
   `wayland`, `libGL` und `libxkbcommon` genau wie beim Paket. Dazu die Werkzeuge der CI und von `scripts/probe.sh`:
   tesseract mit deu und eng (dasselbe wie im Paket), `librsvg` (rsvg-convert), `libwebp` (dwebp), `poppler-utils`
   (pdftoppm), `qpdf`, `govulncheck`, `dbus`, `kdePackages.kwin` (`kwin_wayland --virtual`), `wl-clipboard`, `jq`,
   `dejavu_fonts` und `git`. Gesetzt sind `GOFLAGS=-tags=novulkan,nox11` und `LIBGL_ALWAYS_SOFTWARE=1`. Nicht enthalten
   sind, was nur einzelne CI-Jobs brauchen: Open Sans 3.003 SemiBold für `TestSVGWieEingecheckt` (die CI lädt sie
   per Prüfsumme), ImageMagick für `brand/werkzeug` und qemu-user für den Job `webp-fremd`.
2. **Nicht im Paket:** Die Umgebung ändert weder `packages` noch `apps`. Wer Schnapp nur benutzt, lädt nichts davon.
3. **Prüfung:** `nix flake check` baut die Umgebung mit, der Job `nix` lädt damit auch KWin und seine Abhängigkeiten.
   Ob in der Umgebung `go test ./...` und `scripts/probe.sh` so laufen wie auf dem bisherigen Rechner, zeigt erst die
   Probe auf dem Zielrechner (sie gehört zum Umzug, nicht zu dieser Karte).
4. Die Umgebung kommt mit dem nächsten Tag hinaus; davor gilt sie nur für `main`.
5. **Probe auf dem Zielrechner (09.12.2026, framework):** `nix develop` startet dort aus der Sandbox, Bau und `go vet`
   ohne Befund. Zwei Testpakete scheiterten, beides behoben: `internal/ocr`, weil `t.TempDir` unter einer Standard-ACL
   gruppenbeschreibbare Ordner anlegt (die Tests setzen ihren Ordner jetzt ausdrücklich auf 0700; die Prüfung selbst
   bleibt, ein gruppenbeschreibbarer Ordner ist dort wirklich nicht privat), und `internal/ui`
   (`TestEditorZeichnetRand`) ohne Software-Rendern: Die Umgebung setzt `LIBGL_ALWAYS_SOFTWARE=1`. `scripts/probe.sh`
   mit `kwin_wayland --virtual` prüft die erste Sitzung nach dem Umzug.
