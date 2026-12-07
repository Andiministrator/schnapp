# SPDX-License-Identifier: GPL-3.0-or-later
# Fügt den Eintrag aus der Datei `datei` (maintainer.nix) alphabetisch in maintainers/maintainer-list.nix ein:
# vor dem ersten Schlüssel, der ohne Rücksicht auf Groß- und Kleinschreibung größer ist als `k`.
# Aufruf: awk -v k=SCHLUESSEL -v datei=maintainer.nix -f maintainer-einfuegen.awk maintainer-list.nix > neu
!fertig && match($0, /^  [a-zA-Z0-9_-]+ = \{$/) {
	name = substr($0, 3); sub(/ = \{$/, "", name)
	if (tolower(name) > tolower(k)) { while ((getline zeile < datei) > 0) print zeile; fertig = 1 }
}
{ print }
END { if (!fertig) exit 1 }
