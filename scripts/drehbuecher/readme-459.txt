# Bilder für README.md/README.de.md (Karte #459): docs/images/editor.png (Foto 01) und docs/images/export-for-web.png (Foto 05).
# Testbild (synthetisch, nur Go-Schriften): go run ./scripts/readmebild tmp/readme/app.png
# Aufruf: scripts/probe.sh --sprache en --ende 20 --drehbuch scripts/drehbuecher/readme-459.txt --bild tmp/readme/app.png --breite 1600 --hoehe 1000
# Danach: cp tmp/probe/fotos/<Lauf>/01-editor.png docs/images/editor.png; cp …/05-palette32.png docs/images/export-for-web.png
# Erwartet:
#  01 Editor mit Kasten um „Revenue“ (gewählt, Griffe), Nummern 1 und 2, Text „Best week so far“ mit gebogenem Pfeil auf W8,
#     geschwärztem Schlüssel, Textmarker unter „Keys are shown once“ und einer Reißnaht quer durch die Balken (gestaucht);
#     rechts Schnellstile, Farbe, sechs Ebenen.
#  02 Tafel „Export for web“ mit JPEG, 03 Qualität 60, 04 Liste der Formate offen (seit #486), dann per ↓ ↓ Enter
#     „PNG with palette“, 05 32 Farben (rund 23 kB · 21 %).
warte 1000
taste R
ziehe 932 262 1238 382
warte 300
taste N
klick 932 262
warte 200
klick 908 606
warte 200
taste A
ziehe 590 478 788 462
warte 300
taste T
klick 420 462
warte 200
schreibe Best week so far
taste Enter
warte 200
taste B
ziehe 920 545 1224 580
warte 300
taste H
ziehe 916 688 1116 688
warte 300
taste V
klick 689 470
warte 300
ziehe 689 470 689 418
warte 300
taste X
ziehe 600 736 600 774
warte 600
taste V
klick 1238 330
warte 500
foto 01-editor
taste Strg+Alt+Umschalt+E
warte 2500
foto 02-export
klick 920 889
warte 1500
foto 03-q60
klick 190 847
warte 600
foto 04-liste
taste Runter
taste Runter
taste Enter
warte 2500
klick 259 889
warte 3000
foto 05-palette32
taste Escape
warte 300
