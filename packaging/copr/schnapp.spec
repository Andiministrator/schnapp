# SPDX-License-Identifier: GPL-3.0-or-later
#
# RPM spec for the Schnapp COPR repository (Fedora 45 and newer, EPEL 9 and 10).
# The SRPM is made by .copr/Makefile (COPR source type SCM, build method "make srpm"): it fetches the tag tarball and
# packs the Go modules of both modules with "go mod vendor" as Source1, so the build itself needs no network.
# Checked in containers with packaging/copr/pruefen.sh.
# This spec file was written with the help of an AI assistant (Claude by Anthropic) and reviewed by the maintainer.

# Go binaries carry their own build id; keep DWARF uncompressed for debugedit.
%global goldflags -B gobuildid -compressdwarf=false -linkmode=external

# Go version needed: the toolchain line in go.mod (F-1713, GO-2026-7038). If the distribution ships an older Go
# (EPEL 9 and 10 in December 2026), the build uses the official toolchain from go.dev in Source2, checked against
# go_sha256 (the same archive and checksum as packaging/appimage/bauen.sh). Once the distribution catches up, its own
# Go is used and Source2 stays unpacked.
%global go_min 1.27.5
%global go_sha256 174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91

Name:           schnapp
Version:        0.14.1
Release:        1%{?dist}
Summary:        Screenshot and annotation tool for Wayland

# Schnapp is GPL-3.0-or-later; the other identifiers come from the compiled-in Go modules and, for schnapp-ocr, from
# Tesseract, Leptonica and the Emscripten runtime inside its WebAssembly module (tables in THIRD-PARTY-LICENSES/README.md
# and ocr/THIRD-PARTY-LICENSES/README.md).
License:        GPL-3.0-or-later AND Apache-2.0 AND Apache-2.0 WITH LLVM-exception AND BSD-2-Clause AND BSD-3-Clause AND IJG AND libpng-2.0 AND MIT AND (MIT OR NCSA) AND NCSA AND (Unlicense OR BSD-3-Clause) AND (Unlicense OR MIT) AND Zlib
URL:            https://github.com/Andiministrator/schnapp
Source0:        %{url}/archive/v%{version}/%{name}-%{version}.tar.gz
# Made by packaging/copr/srpm.sh (go mod vendor of the tag), hence no URL.
Source1:        %{name}-%{version}-vendor.tar.gz
Source2:        https://go.dev/dl/go%{go_min}.linux-amd64.tar.gz

ExclusiveArch:  x86_64
BuildRequires:  golang
BuildRequires:  gcc
BuildRequires:  pkgconfig(wayland-client)
BuildRequires:  pkgconfig(wayland-cursor)
BuildRequires:  pkgconfig(wayland-egl)
BuildRequires:  pkgconfig(egl)
BuildRequires:  pkgconfig(xkbcommon)
BuildRequires:  desktop-file-utils

Requires:       hicolor-icon-theme
Recommends:     tesseract
Recommends:     tesseract-langpack-eng
Recommends:     sound-theme-freedesktop
Suggests:       tesseract-langpack-deu
Suggests:       pipewire-utils
Suggests:       libcanberra-gtk3

%description
Capture an area, a window or a screen, annotate with arrows, boxes, step
numbers and stamps, redact for good, and export as PNG, JPEG, SVG, PDF,
GIF or WebP. Works on Wayland: KDE Plasma, GNOME, Sway, Hyprland and
other compositors.

%prep
%autosetup -n %{name}-%{version}
# Source1 holds vendor/ and ocr/vendor/.
tar -xzf %{SOURCE1}

%build
export CGO_CPPFLAGS="%{build_cflags}" CGO_CFLAGS="%{build_cflags}" CGO_CXXFLAGS="%{build_cxxflags}"
export CGO_LDFLAGS="%{build_ldflags}"
export GOFLAGS="-buildmode=pie -trimpath -mod=vendor" GOTOOLCHAIN=local GOPROXY=off
hat="$(go env GOVERSION | sed "s/^go//; s/[ -].*//")"
if [ "$(printf "%%s\n%%s\n" %{go_min} "$hat" | sort -V | head -n 1)" != %{go_min} ]; then
  echo "%{go_sha256}  %{SOURCE2}" | sha256sum -c -
  mkdir -p go-werkzeug
  tar -xzf %{SOURCE2} -C go-werkzeug
  export PATH="$PWD/go-werkzeug/go/bin:$PATH"
fi
go version
# Gio only with Wayland and without Vulkan headers (upstream ADR-0015).
go build -tags novulkan,nox11 -ldflags "%{goldflags} -X main.version=%{version}" -o schnapp ./cmd/schnapp
# schnapp-ocr is a separate module without C code; upstream builds it statically, the RPM links it like schnapp
# (dynamic PIE with the distribution flags).
(cd ocr && go build -ldflags "%{goldflags} -X main.version=%{version}" -o ../schnapp-ocr .)

%install
install -Dm755 schnapp %{buildroot}%{_bindir}/schnapp
install -Dm755 schnapp-ocr %{buildroot}%{_bindir}/schnapp-ocr
# The template starts with comments before [Desktop Entry]; Exec points at /usr/bin/schnapp.
install -d %{buildroot}%{_datadir}/applications
sed -n '/^\[Desktop Entry\]$/,$p' data/schnapp.desktop.in | sed 's|@EXEC@|%{_bindir}/schnapp|g' \
  > %{buildroot}%{_datadir}/applications/schnapp.desktop
install -Dm644 brand/logo/svg/schnapp-symbol-dunkel.svg \
  %{buildroot}%{_datadir}/icons/hicolor/scalable/apps/schnapp.svg
install -d %{buildroot}%{_licensedir}/%{name}/schnapp-ocr
install -pm644 LICENSE %{buildroot}%{_licensedir}/%{name}/LICENSE
cp -p THIRD-PARTY-LICENSES/* %{buildroot}%{_licensedir}/%{name}/
cp -p ocr/THIRD-PARTY-LICENSES/* %{buildroot}%{_licensedir}/%{name}/schnapp-ocr/

%check
desktop-file-validate %{buildroot}%{_datadir}/applications/schnapp.desktop
./schnapp --version | grep -qF %{version}
./schnapp-ocr --version | grep -qF %{version}

%files
%{_licensedir}/%{name}/
%{_bindir}/schnapp
%{_bindir}/schnapp-ocr
%{_datadir}/applications/schnapp.desktop
%{_datadir}/icons/hicolor/scalable/apps/schnapp.svg

%changelog
* Sun Dec 13 2026 Andiministrator <355946+Andiministrator@users.noreply.github.com> - 0.14.1-1
- Flatpak from its own repository; windows and notifications in the Flatpak carry the app ID

* Sun Dec 13 2026 Andiministrator <355946+Andiministrator@users.noreply.github.com> - 0.14.0-1
- Choose the folder and the pattern of the file names; move to the trash through the portal in the Flatpak

* Sat Dec 12 2026 Andiministrator <355946+Andiministrator@users.noreply.github.com> - 0.13.0-2
- Build with the official Go 1.27.5 toolchain where the distribution has an older Go (EPEL 9 and 10)

* Fri Dec 11 2026 Andiministrator <355946+Andiministrator@users.noreply.github.com> - 0.13.0-1
- Capture through the desktop portal (GNOME and others) and Wayland protocols (Sway, Hyprland, labwc, niri, Wayfire, COSMIC)

* Thu Dec 10 2026 Andiministrator <355946+Andiministrator@users.noreply.github.com> - 0.12.0-1
- Detect the capture backend, [capture] backend setting, scrolling capture only where it works

* Wed Dec 09 2026 Andiministrator <355946+Andiministrator@users.noreply.github.com> - 0.11.0-1
- Scrolling capture, image properties and export metadata

* Mon Dec 07 2026 Andiministrator <355946+Andiministrator@users.noreply.github.com> - 0.10.0-1
- First COPR build
