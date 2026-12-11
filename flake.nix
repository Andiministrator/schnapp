# SPDX-License-Identifier: GPL-3.0-or-later
#
# Nix-Flake für Schnapp (ADR-0070): Paket, App und Entwicklungsumgebung für x86_64-linux.
#
#   nix build github:Andiministrator/schnapp      # Paket bauen (main; fest: …/schnapp/<tag> oder …/<commit>)
#   nix run   github:Andiministrator/schnapp      # Bereich aufnehmen
#   nix develop                                   # im Arbeitsbaum: Go, cgo-Bibliotheken und Testwerkzeuge
#
# Als Eingabe einer NixOS-Konfiguration (der erste Tag mit Flake ist v0.10.0):
#   inputs.schnapp.url = "github:Andiministrator/schnapp/<tag>";
#   inputs.schnapp.inputs.nixpkgs.follows = "nixpkgs";
#   environment.systemPackages = [ inputs.schnapp.packages.x86_64-linux.default ];
#
# Das Paket enthält schnapp, schnapp-ocr, die Desktop-Datei (mit Aktionen und Kürzel Druck für „Bereich aufnehmen“)
# und das Symbol. tesseract mit Deutsch und Englisch ist per -ldflags eingebaut, nicht per Wrapper: KWin bis 6.7
# vergleicht den Pfad des laufenden Programms mit Exec= der Desktop-Datei, ein Wrapper bräche die Aufnahme.
{
  description = "Schnapp — screenshot and annotation tool for Wayland";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";

  outputs =
    { self, nixpkgs }:
    let
      system = "x86_64-linux";
      pkgs = nixpkgs.legacyPackages.${system};
      lib = pkgs.lib;

      # Versionsangabe (ADR-0070 Punkt 4): basis ist die letzte Freigabe. Zwischen zwei Releases trägt das Paket den
      # Commit dazu (SemVer-Baumetadaten, wie install.sh mit git describe). Im Release-Commit basis auf die Tag-Version
      # und freigabe = true setzen, im ersten Commit danach freigabe wieder false (docs/qa/sprint-abschluss.md).
      basis = "0.13.0";
      freigabe = false;
      version = if freigabe then basis else "${basis}+git.${self.shortRev or "dirty"}";

      # Nur die eingecheckten Quellen, ohne Board, tmp/ und Doku-Bilder.
      src = lib.fileset.toSource {
        root = ./.;
        fileset = lib.fileset.unions [
          ./go.mod
          ./go.sum
          ./cmd
          ./internal
          ./draw
          ./third_party/gio
          ./ocr
          ./data
          ./brand/logo/svg/schnapp-symbol-dunkel.svg
        ];
      };

      # Go 1.27.5 behebt GO-2026-7038 in encoding/json (F-1709, F-1711). nixpkgs hatte am 11.12.2026 nur 1.27.4; die
      # Bedingung nimmt das Go aus nixpkgs, sobald es 1.27.5 oder neuer ist (dann diesen Block entfernen).
      go =
        if lib.versionAtLeast pkgs.go.version "1.27.5" then
          pkgs.go
        else
          pkgs.go.overrideAttrs (alt: {
            version = "1.27.5";
            src = pkgs.fetchurl {
              url = "https://go.dev/dl/go1.27.5.src.tar.gz";
              hash = "sha256-cri6xmlmaxpycG8HA7q/iTbzFhg6/UzcR5rbKlmzR3k=";
            };
          });
      buildGoModule = pkgs.buildGoModule.override { inherit go; };

      tesseract = pkgs.tesseract.override {
        enableLanguages = [
          "deu"
          "eng"
        ];
      };

      schnapp-ocr = buildGoModule {
        pname = "schnapp-ocr";
        inherit version src;
        modRoot = "ocr";
        vendorHash = "sha256-saTojp+5Gpc3j+o7YJajzvyHcDaPSkJUkx8TjrhY+eE=";
        env.CGO_ENABLED = "0";
        ldflags = [
          "-s"
          "-w"
          "-X main.version=${version}"
        ];
        # Die Tests erkennen echten Text (einige Sekunden); sie laufen in der CI.
        doCheck = false;
        # buildGoModule benennt das Programm nach dem Ordner (ocr).
        postInstall = "mv $out/bin/ocr $out/bin/schnapp-ocr";
        meta = {
          description = "Text recognition helper of Schnapp (Tesseract compiled to WebAssembly)";
          license = lib.licenses.gpl3Plus;
          mainProgram = "schnapp-ocr";
        };
      };

      schnapp = buildGoModule {
        pname = "schnapp";
        inherit version src;
        vendorHash = "sha256-dXYL5bIPBHOvAGhyxXqjbLKXi+gxHssxUUsyHDTQJWU=";
        subPackages = [ "cmd/schnapp" ];
        tags = [
          "novulkan"
          "nox11"
        ];
        ldflags = [
          "-s"
          "-w"
          "-X main.version=${version}"
          "-X github.com/Andiministrator/schnapp/internal/ocr.paketTesseract=${tesseract}/bin/tesseract"
        ];
        nativeBuildInputs = [ pkgs.pkg-config ];
        buildInputs = [
          pkgs.wayland
          pkgs.libGL
          pkgs.libxkbcommon
        ];
        # Die Tests brauchen D-Bus, Schriften und Werkzeuge der CI (.github/workflows/test.yml); sie laufen dort.
        doCheck = false;

        postInstall = ''
          install -Dm755 ${schnapp-ocr}/bin/schnapp-ocr $out/bin/schnapp-ocr
          mkdir -p $out/share/applications
          # Kommentare vor [Desktop Entry] sind Doku der Vorlage; @EXEC@ wird der Pfad im Store (ohne % oder Leerzeichen).
          sed -n '/^\[Desktop Entry\]$/,$p' data/schnapp.desktop.in \
            | sed "s|@EXEC@|$out/bin/schnapp|g" > $out/share/applications/schnapp.desktop
          grep -qxF '[Desktop Entry]' $out/share/applications/schnapp.desktop
          install -Dm644 brand/logo/svg/schnapp-symbol-dunkel.svg \
            $out/share/icons/hicolor/scalable/apps/schnapp.svg
        '';

        # gio lädt libEGL und libwayland-egl zur Laufzeit nicht nach, sie sind gelinkt; der Grafiktreiber kommt unter
        # NixOS über /run/opengl-driver (hardware.graphics). Nichts zu tun.

        passthru = { inherit schnapp-ocr tesseract; };

        meta = {
          description = "Screenshot and annotation tool for Wayland";
          homepage = "https://github.com/Andiministrator/schnapp";
          license = lib.licenses.gpl3Plus;
          platforms = [ "x86_64-linux" ];
          mainProgram = "schnapp";
        };
      };
    in
    {
      packages.${system} = {
        default = schnapp;
        inherit schnapp schnapp-ocr;
      };

      apps.${system}.default = {
        type = "app";
        program = "${schnapp}/bin/schnapp";
        meta.description = "Capture an area of the screen and annotate it";
      };

      checks.${system} = {
        inherit schnapp;
        # Das gebaute Programm startet, nennt die Version, und die Desktop-Datei zeigt auf genau dieses Programm.
        rauch = pkgs.runCommand "schnapp-rauch" { nativeBuildInputs = [ pkgs.binutils ]; } ''
          ${schnapp}/bin/schnapp --version | grep -F ${version}
          ${schnapp}/bin/schnapp-ocr --version | grep -F ${version}
          grep -qxF 'Exec="${schnapp}/bin/schnapp" %f' ${schnapp}/share/applications/schnapp.desktop
          grep -qxF 'X-KDE-DBUS-Restricted-Interfaces=org.kde.KWin.ScreenShot2' ${schnapp}/share/applications/schnapp.desktop
          test -f ${schnapp}/share/icons/hicolor/scalable/apps/schnapp.svg
          # Zwischendateien statt grep -q in einer Pipe: grep -q schließt früh, der Schreiber endet mit SIGPIPE (141).
          ${schnapp.passthru.tesseract}/bin/tesseract --list-langs > sprachen 2>&1
          grep -qx deu sprachen
          grep -qx eng sprachen
          strings ${schnapp}/bin/schnapp > texte
          grep -qF '${schnapp.passthru.tesseract}/bin/tesseract' texte
          touch $out
        '';
      };

      # Entwicklungsumgebung (ADR-0070 Nachtrag 1): Go, cgo-Bibliotheken und alle Werkzeuge, die die Tests der CI und
      # scripts/probe.sh brauchen, für Rechner ohne -dev-Pakete (NixOS). Nicht Teil des Pakets.
      #   nix develop   # dann: go test ./...  (GOFLAGS mit den Gio-Tags ist gesetzt)
      devShells.${system}.default = pkgs.mkShell {
        # go, pkg-config, wayland, libGL, libxkbcommon wie beim Paket
        inputsFrom = [ schnapp ];
        packages = [
          tesseract # Texterkennung mit deu und eng (internal/ocr, CI)
          pkgs.librsvg # rsvg-convert (SVG-Vergleiche)
          pkgs.libwebp # dwebp (TestWebPMitDwebp)
          pkgs.poppler-utils # pdftoppm (PDF-Export)
          pkgs.qpdf # PDF-Prüfungen
          pkgs.govulncheck # Job govulncheck
          pkgs.dbus # dbus-daemon, dbus-run-session (Tests auf eigenem Bus, probe.sh)
          pkgs.kdePackages.kwin # kwin_wayland --virtual für scripts/probe.sh
          pkgs.wl-clipboard # wl-copy, wl-paste (Drehbücher)
          pkgs.jq # probe.sh, CI-Abfrage
          pkgs.dejavu_fonts # Schrift der CI-nahen Läufe (FONTCONFIG_FILE)
          pkgs.git
        ];
        # Rendern in Software wie in der CI (llvmpipe): Ohne Zugriff auf die GPU (Sandbox) wählt Mesa sonst einen Weg,
        # unter dem TestEditorZeichnetRand scheitert (Probe auf einem NixOS-Rechner, 09.12.2026).
        LIBGL_ALWAYS_SOFTWARE = "1";
        # Gio braucht diese Tags (CLAUDE.md); für Probe-Läufe „,probe“ anhängen.
        GOFLAGS = "-tags=novulkan,nox11";
      };

      formatter.${system} = pkgs.nixfmt;
    };
}
