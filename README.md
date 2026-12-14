<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/logo/svg/schnapp-logo-dunkel.svg">
    <img alt="schnapp — screenshots for Linux" src="brand/logo/svg/schnapp-logo-hell.svg" width="520">
  </picture>
</p>

# Schnapp

*English · [Deutsch](README.de.md)*

**Screenshot and annotation tool for Linux on Wayland.** Press **Print**, drag over an area, and
the screenshot is in your library and open in the editor: add arrows, boxes, text, step numbers and stamps, redact
what is secret for good, cut the middle out of a long page, and copy, export, print or drag the result wherever it
needs to go. Schnapp is also a simple image editor.

![The Schnapp editor: tool bar on the left, a screenshot with a box, step numbers, a curved arrow with a label, a highlighter, a redacted key and a torn seam where a strip of the chart was cut out, the sidebar with quick styles, colours and layers on the right](docs/images/editor.png)

## Features

**Capture**
- Area (the default, on the **Print** key), a monitor, all monitors as one image, a window, or the last area again.
- A delay with a visible countdown over the chosen area, the mouse pointer if you want it, a shutter sound.
- A long page as one image (*Scrolling capture*): Schnapp scrolls the chosen area and joins the parts, or you scroll
  yourself while it keeps capturing.
- Every screenshot lands in a library (`~/Pictures/schnapp/YYYY-MM/`, folder and file names adjustable) with previews,
  keywords, search and a bar of recent captures in the editor.

**Annotate**
- Arrows (straight or bent, nine kinds of heads), lines, freehand strokes, a highlighter, boxes, ellipses, polygons.
- Text and text fields that wrap, speech and thought bubbles, step numbers that count by themselves, twelve stamps.
- A magnifier that enlarges a spot beside it, and a spotlight that darkens everything else.
- Colours with opacity, palettes, an eyedropper for the whole screen, outlines, drop shadows, dashed and dotted lines,
  quick styles; every tool remembers its own settings.
- Layers with opacity, groups, several objects at once, align and distribute, rotate, snapping with guide lines,
  copy and paste between screenshots, undo for everything.

**Redact for real**
- Black out, pixelate or blur a rectangle, an ellipse, a lasso shape or several parts at once.
- Redaction overwrites the pixels of the image itself, also in the original kept in the working file: what is blacked
  out is in no saved or exported file.

**Crop, cut out, frame**
- Crop without losing anything: the original stays in the file and the crop can be undone at any time.
- Cut out the middle of a long page; the seam shows torn paper, a wave or a zigzag.
- Add a margin, change the output size, add a border, rounded corners or a drop shadow around the image.

**Share**
- Copy to the clipboard (the copy stays after the editor closes), or copy the text in the image (OCR, runs locally).
- Export as PNG, JPEG, SVG, PDF, GIF or WebP with a preview of the result and its file size; *Export for web* shows
  the original and the compressed image side by side.
- Print with a page preview, drag a screenshot into a file manager, a mail or a chat.
- Give an image a title, author, copyright and description (*Properties…*); an export carries them, with the
  library's keywords, only if you tick *Include metadata*.

![Export for web: the original PNG of 109 kB on the left, a PNG with a palette of 32 colours of 23 kB on the right, with format, dithering and a colour slider below](docs/images/export-for-web.png)

**For scripts and AI agents**
- Capture to a file, export or annotate and redact a file from the command line, without a window.
- An MCP server (`schnapp mcp`) for AI agents, off until you allow it — see [`docs/agents.md`](docs/agents.md).

The working file is an ordinary PNG with the editing data in two private chunks, so every image viewer shows it;
the format is specified in [`docs/format.md`](docs/format.md).

## Requirements

- Linux on Wayland. On **KDE Plasma 6** KWin captures the screen. On Sway, Hyprland, labwc, niri, Wayfire and
  COSMIC Schnapp uses their Wayland screen capture protocols, elsewhere the desktop portal, for example on GNOME. Schnapp picks the way itself; `[capture] backend` in [`docs/settings.md`](docs/settings.md) sets it. Tried
  on KDE Plasma and, nested, on Sway, labwc, niri, Wayfire and COSMIC, and in test machines with GNOME and with
  Hyprland.
- To build: Go 1.27 or newer, a C compiler and the development files of `libwayland`, `libegl` and `libxkbcommon`
  (Debian/Ubuntu: `libwayland-dev libegl-dev libxkbcommon-dev`).
- Optional: `tesseract` with the language data you need for *Copy text from image*; without it Schnapp uses its own
  slower helper `schnapp-ocr` with English and German built in.
- Optional: `canberra-gtk-play`, or `pw-play`/`paplay` with a sound theme that has `camera-shutter`, for the shutter
  sound; without them captures stay silent.

## Install

```sh
git clone https://github.com/Andiministrator/schnapp.git
cd schnapp
./install.sh
```

`install.sh` builds Schnapp and installs it for the current user (the version comes from `git describe`; without a
reachable tag it reads `0.0.0-dev+<hash>`, with changed files `0.0.0-dev+<hash>.dirty`):

| File | Location |
|---|---|
| Program | `$PREFIX/bin/schnapp` (default `~/.local/bin/schnapp`) |
| Text recognition helper | `$PREFIX/bin/schnapp-ocr` (used when `tesseract` is missing) |
| Desktop file | `$XDG_DATA_HOME/applications/schnapp.desktop` (default `~/.local/share/applications/`) |
| Icon | `$XDG_DATA_HOME/icons/hicolor/scalable/apps/schnapp.svg` |

Make sure `~/.local/bin` is in your `PATH`. The desktop file sets the shortcut **Print** for "Capture Area" and lists
PNG and JPEG, so file managers offer Schnapp under "Open with"; it carries the absolute path of the program (KDE
Plasma 6.7 and older bind the screenshot permission to it). Spectacle uses **Print** as well: if both are
installed, turn off Spectacle's shortcut in the system settings (Shortcuts). Other desktops ignore the shortcut in
the desktop file: bind a key to `schnapp` in their keyboard settings, on Sway for example `bindsym Print exec schnapp`.
If building `schnapp-ocr` fails (for
example without network access for its Go modules), Schnapp is installed anyway and the script warns.
Desktop tools may update their caches as well (menu database; the icon cache only if one exists).
`./install.sh --uninstall` removes exactly these four files, `./install.sh --help` lists the options.

### NixOS and Nix

The repository is a Nix flake (x86_64-linux). It builds `schnapp` and `schnapp-ocr`, installs the desktop file and the
icon, and brings Tesseract with English and German built in:

```sh
nix run github:Andiministrator/schnapp            # try it (on NixOS; elsewhere the graphics driver may not be found)
nix profile install github:Andiministrator/schnapp
```

In a NixOS configuration, pin a release tag or commit and let the flake follow your `nixpkgs`:

```nix
inputs.schnapp.url = "github:Andiministrator/schnapp/<tag>";
inputs.schnapp.inputs.nixpkgs.follows = "nixpkgs";
# …
environment.systemPackages = [ inputs.schnapp.packages.x86_64-linux.default ];
```

The shutter sound needs a sound player (`canberra-gtk-play`, `pw-play` or `paplay`) and a sound theme with
`camera-shutter` (for example `sound-theme-freedesktop`) on the system; without them Schnapp stays silent.

### Fedora, CentOS Stream, RHEL and derivatives (COPR)

A [COPR repository](https://copr.fedorainfracloud.org/coprs/andiministrator/schnapp/) carries Schnapp for Fedora 45 and
Rawhide, CentOS Stream 9, and EPEL 9 and 10 (for RHEL, AlmaLinux, Rocky and CentOS Stream 10), x86_64 only. Installation
is tested on Fedora 45, CentOS Stream 9 and 10, AlmaLinux 9 and 10 and Rocky Linux 9; RHEL itself is untested.

```sh
sudo dnf copr enable andiministrator/schnapp
sudo dnf install schnapp
```

Updates then come with `dnf upgrade`. If `dnf copr` is missing (minimal installs), install `dnf-plugins-core` first.
EPEL is not needed.

### Debian, Ubuntu, Fedora and Arch (openSUSE untested)

Each release carries a `.deb`, an `.rpm` and an Arch package on the [release page](https://github.com/Andiministrator/schnapp/releases). You can also build them
yourself (needs Go, git and docker only for the checks): `packaging/bauen.sh` writes a `.deb`, an `.rpm` and an Arch package to `tmp/pakete/`, then install it
with `apt install ./schnapp_….deb`, `dnf install ./schnapp-….rpm` or `pacman -U schnapp-….pkg.tar.zst`. Arch users
can also build `packaging/aur/PKGBUILD` with `makepkg -si`.

### AppImage

For other distributions there is an AppImage (x86_64, glibc 2.34 or newer, Wayland desktop) on the
[release page](https://github.com/Andiministrator/schnapp/releases); `packaging/appimage/bauen.sh` builds it in a container (docker) into `tmp/appimage/`. It brings no libraries of its own; Wayland, EGL and xkbcommon
come from the system. Under KDE Plasma 6.7 and older the AppImage cannot take screenshots (KWin binds the permission to
the path of an installed program); use a package or `install.sh` there.

### Flatpak

Since version 0.14.1, Schnapp comes as a Flatpak from its own repository (x86_64, Wayland desktop). Install
it with updates:

```sh
flatpak install https://andiministrator.github.io/schnapp/schnapp.flatpakref
```

Updates then come with `flatpak update` or in Discover and GNOME Software. The runtime comes from Flathub, and flatpak
adds that remote if it is missing. Each release also carries a `.flatpak` file for installing without the repository.
It gets no updates; install from the `.flatpakref` for those. Schnapp is not on Flathub.

In the sandbox Schnapp can write only to `~/Pictures/schnapp`, the default library folder. To use another folder,
share it first, for example `flatpak override --user --filesystem=~/Documents io.github.andiministrator.Schnapp`.

The agent interface (`schnapp mcp`) does not work in the Flatpak yet. The sandbox cannot read the agent settings, so
every call that needs consent is refused. Use a package for agents until this is fixed.

## Getting started

1. Press **Print** (or run `schnapp`). The screen freezes; drag over the part you want. **Esc** cancels.
2. The editor opens with the screenshot, which is already saved in the library.
3. Pick a tool with a key or from the tool bar on the left and draw. **Esc** steps back, **Ctrl+Z** undoes.
4. **Ctrl+C** copies the finished image, **Ctrl+Shift+E** exports it, **Ctrl+W** closes. Changes are saved when the
   window closes.

**F1** in the editor shows all keyboard shortcuts; every action is also in the menus. The most important ones:

| Key | Tool | Key | Tool | Key | Tool |
|---|---|---|---|---|---|
| **V** | Select | **T** | Text | **B** | Redact (black) |
| **A** | Arrow | **K** | Speech bubble | **P** | Pixelate |
| **I** | Line | **N** | Step number | **U** | Blur |
| **F** | Freehand | **S** | Stamp | **Q** | Area (copy, crop, redact a shape) |
| **H** | Highlighter | **M** | Magnifier | **C** | Crop |
| **R** / **E** / **G** | Box / ellipse / polygon | **L** | Spotlight | **X** | Cut out |

| Key | Action | Key | Action |
|---|---|---|---|
| **Ctrl+Z** / **Ctrl+Shift+Z** | Undo / redo | **Ctrl+C** / **Ctrl+V** | Copy image or annotations / paste annotations |
| **Ctrl+S** | Save | **Ctrl+Shift+E** | Export with preview |
| **Ctrl+N** | New capture | **Ctrl+Alt+Shift+E** | Export for web |
| **Ctrl+O** | Open a file | **Ctrl+P** | Print |
| **Ctrl+0** / **Ctrl+1** | Fit / 100 % | **Ctrl+Shift+T** | Copy text from image |
| **Ctrl+G** | Group | **Ctrl+Shift+L** | Library |
| **Space**+drag | Move the view | **Ctrl+,** | Settings |

Common commands:

| Command | What it does |
|---|---|
| `schnapp` | capture an area (the default) |
| `schnapp --screen` / `--window` / `--repeat` | capture a monitor, a window, or the last area again |
| `schnapp --scroll` | capture a long page: select an area, Schnapp scrolls and joins the parts |
| `schnapp --delay=5` | capture after a countdown of 5 seconds |
| `schnapp FILE` | open a PNG or JPEG in the editor |
| `schnapp --output=shot.png` | capture straight to a file, without library and editor |
| `schnapp --help` | all options |

The [user guide](docs/guide.md) describes every tool, menu, key and command-line option in detail.

## Documentation

- [User guide](docs/guide.md) — the editor, the library and the command line in detail.
- [Settings](docs/settings.md) — `settings.ini` and the other settings files, export and import.
- [Scripts and AI agents](docs/agents.md) — `--output`, `--export`, `--annotate` and the MCP server.
- [File format](docs/format.md) — the working file (PNG with `snAP` and `snAO` chunks), with examples in
  `testdata/format/`.
- [Contributing](CONTRIBUTING.md) — how the project is made and how to build and test it.

User-facing documents exist in English and German. The project's working documents — requirements, architecture
decisions (`docs/adr/`), QA checklists, findings, research notes (`knowledge/`) and the corporate design (`brand/`) —
are written in German.

## Status

Version 0.14.1 comes as a Flatpak from its own repository, with updates. Version 0.14.0 lets you choose the folder and the file names of captures, with placeholders for date, time, a counter,
the monitor and, under KDE, the window title and program, and it is ready for the Flatpak sandbox. Version 0.13.0 took
screenshots beyond KDE Plasma. On GNOME and other desktops it uses the desktop portal. On Sway, Hyprland, labwc, niri,
Wayfire and COSMIC it uses their Wayland protocols. GNOME and Hyprland were tried in test machines. Version 0.12.0 checked how the desktop lets it take screenshots and said clearly when something is
not possible there (`[capture] backend`), and `nix develop` set up everything for development. Version 0.11.0 before it captured long pages by scrolling, gave images a title, author, copyright and description that
an export writes only with *Include metadata*, and brought a COPR repository for Fedora and RHEL. Version 0.10.0 was the first release with packages: deb, rpm, Arch and an AppImage on the
[release page](https://github.com/Andiministrator/schnapp/releases), and a Nix flake for NixOS. Version 0.9.0 added delayed capture with a visible countdown, a shutter sound, an eyedropper
for the whole screen, the image size and margin dialogs, the print and export previews, GIF, WebP and PNG with a
palette, and *Export for web*. Version 0.8.0 before it brought ellipses, polygons, freehand lines, the highlighter,
arrow heads and line styles, stamps and spotlights; rotating, grouping, aligning, drop shadows and outlines; the area
tool with any shape; image size, margin, border and print; copying annotations between captures, dragging captures
into other programs, and exporting and importing the settings.

Planned:
- Packages: Schnapp in the AUR (as soon as the AUR accepts new accounts again) and in nixpkgs.
- A stamp collection with search and your own stamps.

## Building from source

Gio needs cgo and the build tags `novulkan,nox11`, which you pass through `GOFLAGS` (no need to change your Go
environment):

```sh
export GOFLAGS=-tags=novulkan,nox11
go build -trimpath -o schnapp ./cmd/schnapp
go vet ./... && go test ./...
```

| Path | What it is | How to check it |
|---|---|---|
| `.` (root) | Go module `github.com/Andiministrator/schnapp`: the program `cmd/schnapp` and its packages under `internal/` (capture through KWin, the document model, file format and exports, renderer, library, settings, editor in Gio, translations in `internal/po/`) | `go vet ./... && go test ./...` (with `GOFLAGS` as above) |
| `ocr/` | Go module of the text recognition helper `schnapp-ocr` (Tesseract compiled to WebAssembly) | `cd ocr && go vet ./... && go test ./...` |
| `draw/` | Go module `github.com/Andiministrator/schnapp/draw`: SVG parsing, an anti-aliased rasterizer, numeric helpers (standard library only) | `cd draw && go vet ./... && go test ./...` |
| `brand/` | Logo, colours and corporate design ([`brand/corporate-design.md`](brand/corporate-design.md), German, with PDF) | `cd brand/werkzeug && go run . paket` rebuilds the logo files |
| `third_party/gio/` | [Gio](https://gioui.org) with our patch (full screen on a chosen monitor, fractional scaling, cursor at mixed scales, images on the clipboard, multiply blending), used via `replace` in `go.mod` | `third_party/gio-patch.sh pruefen`, see [`third_party/README.md`](third_party/README.md) (German) |
| `packaging/` | Package description for deb, rpm and Arch ([nfpm](https://nfpm.goreleaser.com)), the AUR `PKGBUILD`, the nixpkgs `package.nix` and the COPR spec | `packaging/bauen.sh` builds the three packages into `tmp/pakete/`, `packaging/pruefen.sh` installs and starts them in Debian, Ubuntu, Fedora and Arch containers (docker), `packaging/aur/pruefen.sh` builds the `PKGBUILD` with `makepkg`, `packaging/nixpkgs/pruefen.sh` builds the nixpkgs `package.nix` against current nixpkgs, `packaging/copr/pruefen.sh` builds and installs the COPR RPM in Fedora and CentOS Stream containers, `packaging/appimage/bauen.sh` and `pruefen.sh` build and check the AppImage |
| `flake.nix` | Nix flake (see [NixOS and Nix](#nixos-and-nix)) | `nix flake check` |

## AI disclosure

Most of the code and documentation in this repository is written by an AI model (Anthropic Claude) under the
direction and review of the maintainer. Decisions are recorded in `docs/adr/`. See [`CONTRIBUTING.md`](CONTRIBUTING.md).

## Licence

GPL-3.0-or-later, see [`LICENSE`](LICENSE). The logo uses outlines of Open Sans (SIL Open Font License 1.1). The Go modules compiled into `schnapp` are listed with their licences in [`THIRD-PARTY-LICENSES/`](THIRD-PARTY-LICENSES/README.md). Bundled third-party code keeps its own licence: the Gio patch
(`third_party/gio-ausgabe.patch`, applied in `third_party/gio/`) applies to Gio (Unlicense OR MIT) and contains code generated from
wayland-protocols (MIT); `internal/raster16` is taken from golang.org/x/image/vector (BSD-3-Clause, see
`internal/raster16/LICENSE`). The text recognition helper `schnapp-ocr` (module `ocr/`) contains Tesseract, Leptonica
and further third-party parts, listed with their licences in [`ocr/THIRD-PARTY-LICENSES/`](ocr/THIRD-PARTY-LICENSES/README.md);
this software is based in part on the work of the Independent JPEG Group.
