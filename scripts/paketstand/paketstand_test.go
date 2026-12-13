// SPDX-License-Identifier: GPL-3.0-or-later

// Package paketstand hält die Versionsangaben der Paketbeschreibungen stimmig (Kritik A-4 zur Sitzung 06.12.2026,
// ADR-0070 Punkt 4, ADR-0071 Punkt 5): flake.nix (basis, freigabe), packaging/aur/PKGBUILD und .SRCINFO,
// packaging/nixpkgs/package.nix (ADR-0075 Nachtrag 2), packaging/copr/schnapp.spec (Nachtrag 3),
// packaging/obs/PKGBUILD (Nachtrag 5). Dazu freigabe_test.go: version.sh und freigabe-pruefen.sh in Wegwerf-Repos
// (F-1607, ADR-0074 Nachtrag 3).
package paketstand

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const wurzel = "../.."

func lies(t *testing.T, pfad string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(wurzel, pfad))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// einmal liefert die erste Gruppe des genau einmal passenden Musters.
func einmal(t *testing.T, text, was string, muster *regexp.Regexp) string {
	t.Helper()
	m := muster.FindAllStringSubmatch(text, -1)
	if len(m) != 1 {
		t.Fatalf("%s: %d Treffer für %v, erwartet genau einen", was, len(m), muster)
	}
	return m[0][1]
}

var semver = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

// kleinerGleich vergleicht zwei X.Y.Z.
func kleinerGleich(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			return x < y
		}
	}
	return true
}

// srcinfo liest die Werte eines Schlüssels aus .SRCINFO (eingerückt „schlüssel = wert“).
func srcinfo(text, schluessel string) []string {
	var r []string
	for _, z := range strings.Split(text, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(z), " = "); ok && k == schluessel {
			r = append(r, v)
		}
	}
	return r
}

func TestPaketstand(t *testing.T) {
	flake := lies(t, "flake.nix")
	basis := einmal(t, flake, "flake.nix basis", regexp.MustCompile(`(?m)^\s*basis = "([^"]*)";`))
	freigabe := einmal(t, flake, "flake.nix freigabe", regexp.MustCompile(`(?m)^\s*freigabe = (true|false);`))
	if !semver.MatchString(basis) {
		t.Fatalf("basis %q ist kein X.Y.Z", basis)
	}

	pkg := lies(t, "packaging/aur/PKGBUILD")
	pkgver := einmal(t, pkg, "PKGBUILD pkgver", regexp.MustCompile(`(?m)^pkgver=(\S+)$`))
	pkgrel := einmal(t, pkg, "PKGBUILD pkgrel", regexp.MustCompile(`(?m)^pkgrel=(\S+)$`))
	summe := einmal(t, pkg, "PKGBUILD sha256sums", regexp.MustCompile(`(?m)^sha256sums=\('([0-9a-f]{64})'\)$`))
	src := lies(t, "packaging/aur/.SRCINFO")
	for k, soll := range map[string]string{"pkgver": pkgver, "pkgrel": pkgrel, "sha256sums": summe} {
		if got := srcinfo(src, k); len(got) != 1 || got[0] != soll {
			t.Errorf(".SRCINFO %s = %v, PKGBUILD sagt %q (makepkg --printsrcinfo > .SRCINFO)", k, got, soll)
		}
	}
	// Das PKGBUILD baut einen veröffentlichten Tag; es kann nie weiter sein als die Basis des Flakes.
	if !semver.MatchString(pkgver) || !kleinerGleich(pkgver, basis) {
		t.Errorf("PKGBUILD pkgver %q nach flake.nix basis %q", pkgver, basis)
	}

	// package.nix für nixpkgs (ADR-0075 Nachtrag 2) baut denselben Tag wie das PKGBUILD; beide hebt derselbe Schritt
	// nach dem Tag (docs/qa/sprint-abschluss.md), den Quell-Hash zeigt packaging/nixpkgs/pruefen.sh („got:“).
	nix := lies(t, "packaging/nixpkgs/package.nix")
	if v := einmal(t, nix, "package.nix version", regexp.MustCompile(`(?m)^  version = "([^"]*)";$`)); v != pkgver {
		t.Errorf("packaging/nixpkgs/package.nix version %q, PKGBUILD pkgver %q", v, pkgver)
	}
	einmal(t, nix, "package.nix tag", regexp.MustCompile(`(?m)^    (tag) = "v\$\{finalAttrs\.version\}";$`))

	// PKGBUILD für den openSUSE Build Service (ADR-0075 Nachtrag 5): derselbe Tag, derselbe Tarball wie im AUR; die
	// Summe des Vendor-Archivs ist eine echte (VENDOR_SUMME nur, solange es zum Tag noch kein Release-Asset gibt).
	obs := lies(t, "packaging/obs/PKGBUILD")
	if v := einmal(t, obs, "obs/PKGBUILD pkgver", regexp.MustCompile(`(?m)^pkgver=(\S+)$`)); v != pkgver {
		t.Errorf("packaging/obs/PKGBUILD pkgver %q, AUR-PKGBUILD %q", v, pkgver)
	}
	if v := einmal(t, obs, "obs/PKGBUILD Tarball-Summe", regexp.MustCompile(`(?m)^sha256sums=\('([0-9a-f]{64})'$`)); v != summe {
		t.Errorf("packaging/obs/PKGBUILD Tarball-Summe %s, AUR-PKGBUILD %s", v, summe)
	}
	// Den Platzhalter gibt es nur für 0.12.0 (vor dem ersten Release-Asset); ein gehobenes pkgver braucht die echte Summe
	// (Kritik 10.12. K-5).
	if v := einmal(t, obs, "obs/PKGBUILD Vendor-Summe", regexp.MustCompile(`(?m)^ {12}'([0-9a-f]{64}|VENDOR_SUMME)'\)$`)); v == "VENDOR_SUMME" && pkgver != "0.12.0" {
		t.Errorf("packaging/obs/PKGBUILD: Vendor-Summe fehlt für %s (sha256sum des Release-Assets schnapp-%s-vendor.tar.gz)", pkgver, pkgver)
	}

	// RPM-Spec für COPR (ADR-0075 Nachtrag 3): Version wie das PKGBUILD, der jüngste %changelog-Eintrag nennt sie.
	spec := lies(t, "packaging/copr/schnapp.spec")
	if v := einmal(t, spec, "schnapp.spec Version", regexp.MustCompile(`(?m)^Version:\s+(\S+)$`)); v != pkgver {
		t.Errorf("packaging/copr/schnapp.spec Version %q, PKGBUILD pkgver %q", v, pkgver)
	}
	// Die Go-Mindestversion der Spec folgt go.mod (sonst bricht der COPR-Bau nach einem Heben, Kritik K-A7), und zwar der
	// toolchain-Zeile, wenn es eine gibt: Die Spec baut mit GOTOOLCHAIN=local, ein älteres Distro-Go trüge sonst die
	// Schwachstelle, derentwegen toolchain gehoben wurde (F-1713, GO-2026-7038).
	gm := lies(t, "go.mod")
	goMod := einmal(t, gm, "go.mod go", regexp.MustCompile(`(?m)^go (\S+)$`))
	if m := regexp.MustCompile(`(?m)^toolchain go(\S+)$`).FindAllStringSubmatch(gm, -1); len(m) == 1 {
		goMod = m[0][1]
	} else if len(m) > 1 {
		t.Errorf("go.mod: %d toolchain-Zeilen", len(m))
	}
	// Seit ADR-0075 Nachtrag 7 baut die Spec bei älterem Distro-Go mit dem offiziellen Go aus Source2 (go_min, go_sha256);
	// Archiv und Summe sind dieselben wie im AppImage-Bau, damit eine Hebung nicht nur an einer Stelle landet.
	goMin := einmal(t, spec, "schnapp.spec go_min", regexp.MustCompile(`(?m)^%global go_min (\S+)$`))
	if goMin != goMod {
		t.Errorf("schnapp.spec go_min %s, go.mod (toolchain, sonst go) sagt %s", goMin, goMod)
	}
	goSumme := einmal(t, spec, "schnapp.spec go_sha256", regexp.MustCompile(`(?m)^%global go_sha256 ([0-9a-f]{64})$`))
	einmal(t, spec, "schnapp.spec Source2", regexp.MustCompile(`(?m)^Source2:\s+(https://go\.dev/dl/go%\{go_min\}\.linux-amd64\.tar\.gz)$`))
	appimage := lies(t, "packaging/appimage/bauen.sh")
	if v := einmal(t, appimage, "bauen.sh GO_ARCHIV", regexp.MustCompile(`(?m)^GO_ARCHIV=(\S+)$`)); v != "go"+goMin+".linux-amd64.tar.gz" {
		t.Errorf("packaging/appimage/bauen.sh GO_ARCHIV %s, schnapp.spec go_min %s", v, goMin)
	} else if s := einmal(t, appimage, "bauen.sh GO_SHA256", regexp.MustCompile(`(?m)^GO_SHA256=([0-9a-f]{64})$`)); s != goSumme {
		t.Errorf("schnapp.spec go_sha256 %s, packaging/appimage/bauen.sh GO_SHA256 %s", goSumme, s)
	}
	if regexp.MustCompile(`(?m)^BuildRequires:\s+golang\s*>`).MatchString(spec) {
		t.Errorf("schnapp.spec: BuildRequires golang mit Mindestfassung — EPEL baut dann nicht, go_min regelt das (ADR-0075 Nachtrag 7)")
	}
	release := einmal(t, spec, "schnapp.spec Release", regexp.MustCompile(`(?m)^Release:\s+(\d+)%\{\?dist\}$`))
	if i := strings.Index(spec, "\n%changelog\n"); i < 0 {
		t.Errorf("schnapp.spec ohne %%changelog")
	} else if kopf, _, _ := strings.Cut(spec[i+len("\n%changelog\n"):], "\n"); !strings.HasSuffix(kopf, " - "+pkgver+"-"+release) {
		t.Errorf("schnapp.spec: jüngster %%changelog-Eintrag %q nennt nicht %s", kopf, pkgver)
	}

	// Release-Notizen (ADR-0074 Punkt 3, Kritik zum Abschluss Sprint 16, F-1602): Liegen Notizen für eine Version über
	// der Basis, ist das der Freigabe-Commit — dann müssen basis dieser Version entsprechen und freigabe = true sein,
	// sonst trüge der Tag ein Flake mit der Vorversion. Umgekehrt braucht freigabe = true die Notizen zu basis. Geht ohne
	// git, also auch im flachen Klon der CI.
	notizen, err := filepath.Glob(filepath.Join(wurzel, "docs/releases/v*.md"))
	if err != nil {
		t.Fatal(err)
	}
	hoechste := ""
	for _, n := range notizen {
		v := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(n), "v"), ".md")
		if !semver.MatchString(v) {
			t.Errorf("Notizdatei %s ist nicht vX.Y.Z.md", filepath.Base(n))
			continue
		}
		if hoechste == "" || !kleinerGleich(v, hoechste) {
			hoechste = v
		}
	}
	if hoechste != "" && !kleinerGleich(hoechste, basis) {
		t.Errorf("docs/releases/v%s.md liegt vor, flake.nix sagt basis %q, freigabe %s (Freigabe-Commit: basis = %s, freigabe = true)", hoechste, basis, freigabe, hoechste)
	}
	if freigabe == "true" {
		if _, err := os.Stat(filepath.Join(wurzel, "docs/releases", "v"+basis+".md")); err != nil {
			t.Errorf("flake.nix freigabe = true für %s, aber docs/releases/v%s.md fehlt", basis, basis)
		}
	}

	// AppStream-Metainfo (Flatpak, ADR-0082, früher Flathub-Karte #514; Kritik Abschluss S19 D-2, F-1679): Der oberste <release> nennt basis, mit
	// Datum JJJJ-MM-TT. Im Freigabe-Commit kommt also die neue Version oben dazu; vergessen, zeigten Software-Zentren
	// für das Flatpak des Tags eine Version ohne Eintrag.
	meta := lies(t, "data/io.github.andiministrator.Schnapp.metainfo.xml")
	if m := regexp.MustCompile(`<release version="([^"]*)" date="([^"]*)"`).FindStringSubmatch(meta); m == nil {
		t.Errorf("Metainfo ohne <release version=… date=…>")
	} else if m[1] != basis || !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(m[2]) {
		t.Errorf("Metainfo: oberster Release %q vom %q, flake.nix basis %q (Freigabe-Commit: <release version=\"%s\" date=\"JJJJ-MM-TT\"> oben)", m[1], m[2], basis, basis)
	}

	// Mit git: Auf einem v-Tag müssen basis gleich dem Tag und freigabe = true sein; sonst ist basis der letzte
	// erreichbare Tag (oder freigabe = true als Release-Kandidat vor dem Tag mit basis darüber). Ohne git oder ohne
	// Tags (flacher Klon der CI) entfällt dieser Teil.
	tag, err := exec.Command("git", "-C", wurzel, "describe", "--tags", "--exact-match", "--match", "v[0-9]*", "HEAD").Output()
	if err == nil {
		v := strings.TrimPrefix(strings.TrimSpace(string(tag)), "v")
		if basis != v || freigabe != "true" {
			t.Errorf("HEAD trägt den Tag v%s, flake.nix sagt basis %q, freigabe %s (Release-Commit: basis = Tag, freigabe = true)", v, basis, freigabe)
		}
		return
	}
	letzter, err := exec.Command("git", "-C", wurzel, "describe", "--tags", "--abbrev=0", "--match", "v[0-9]*", "HEAD").Output()
	if err != nil {
		return
	}
	l := strings.TrimPrefix(strings.TrimSpace(string(letzter)), "v")
	switch {
	case freigabe == "false" && basis != l:
		t.Errorf("flake.nix basis %q, letzter Tag v%s (basis ist die letzte Freigabe)", basis, l)
	case freigabe == "true" && (basis == l || !kleinerGleich(l, basis)):
		t.Errorf("flake.nix freigabe = true nach dem Tag v%s mit basis %q (nach dem Tag freigabe = false)", l, basis)
	}
}
