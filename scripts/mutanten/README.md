# Mutationsprobe (F-371)

Prüft, ob die Tests eine gezielte Fehlerstelle im Produktcode bemerken: Je Mutant wird genau eine Stelle geändert, das
Paket getestet, und mindestens ein Test muss rot werden. Eigenes Go-Modul (nur Standardbibliothek), damit
`go build ./...` und `go test ./...` im Wurzelmodul es nicht einfangen.

## Aufruf

```bash
cd scripts/mutanten
go run . -wurzel ../..                   # alle Gruppen
go run . -wurzel ../.. -gruppe capture   # eine Gruppe (Dateiname ohne .json)
go run . -wurzel ../.. -nur "C1 NeuKWin ohne Präfix"
go run . -wurzel ../.. -trocken          # nur prüfen, dass jedes Muster genau einmal vorkommt
go run . -wurzel ../.. -trocken -bau -seit origin/main  # dazu jeden geänderten Mutanten bauen (vor dem Push, F-1712)
go run . -wurzel ../.. -seit v0.10.0     # nur Mutanten der seit dem Tag geänderten Dateien
go run . -wurzel ../.. -gruppe ui -voll  # ohne Schnellweg, jeder Mutant über das ganze Paket
go run . -wurzel ../.. -teil 3/20 -annotationen  # Teil 3 von 20 (ganze Gruppen), Beanstandungen auch als ::error
```

**In der CI** (ADR-0076 Nachtrag 3, Karte #539): Der Workflow `.github/workflows/mutanten.yml` fährt montags und
donnerstags alle Mutanten echt, verteilt auf 20 Jobs (`-teil K/20`). `-teil` verteilt ganze Gruppen der Größe nach
absteigend auf den jeweils kleinsten Teil; die Verteilung hängt nur von den Gruppendateien ab. `-annotationen` gibt
jeden Mutanten mit ÜBERLEBT oder FEHLER zusätzlich als `::error` an seiner Produktdatei aus, einen als äquivalent
markierten, der rot wird, als `::warning`. Die Zuordnung liegt je Teil im Actions-Cache. Der echte Lauf baut jeden
Mutanten; ein Muster, das nicht mehr baut, ist dort FEHLER „Bau“ (F-1651), im Trockenlauf dagegen „MUSTER OK“.

**Trockenlauf mit Bau (F-1712):** `-trocken -bau` setzt jeden Mutanten mit passendem Muster in einer Kopie ein (wie der
echte Lauf, unter `tmp/mutanten/lauf-…`) und baut das Paket samt Tests (`go test -c -vet=off`, gleiche Flags und
Build-Cache), ohne einen Test laufen zu lassen. Ausgang je Mutant `BAU OK` oder FEHLER „Bau: …“ mit der Meldung des
Compilers; die Summe nennt „Gebaut: N von M“. Ein Mutant kostet gut eine Sekunde (`cmd-mcp`: 99 Mutanten in 145 s),
alle Gruppen rund zwei Stunden. Darum vor dem Push mit `-seit origin/main` (oder `-gruppe`, `-nur`) eingrenzen. Für den
Bau wählt das die Mutanten geänderter Produktdateien und die geänderten Einträge geänderter Gruppendateien (ein
geänderter Testordner zählt hier nicht, anders als beim echten Lauf; ADR-0076 Nachtrag 4 Punkt 4). Je Paket baut der
Lauf zuerst einmal ohne Mutation; scheitert das, heißt jeder Mutant des Pakets „Ausgangslage baut nicht“. Anlass war H490-1:
Das Muster passte („MUSTER OK“), ließ aber `kopieZu` unbenutzt und baute nicht; erst der volle Lauf der CI fand es.
`-bau` ohne `-trocken` ist ein Aufruffehler (der echte Lauf baut ohnehin).

Exit 0 nur, wenn jeder nicht als äquivalent markierte Mutant ROT ist; ÜBERLEBT und FEHLER (Muster nicht genau einmal
gefunden, Bau schlägt fehl, kein Test benannt) geben Exit 1.

**HÄNGT** (F-478) ist ein eigener Status und **zählt als rot**: Das Paket endete am Test-Timeout (`-timeout`, Vorgabe
10 Minuten, je Mutant über `timeout` kürzbar), und `go test` nannte laufende Tests („running tests:“) — mindestens ein
Test war gestartet und kam nicht zurück, der Mutant ist also bemerkt, auch wenn kein Test ein `--- FAIL` ausgibt. Fiel
vorher ein Test, ist der Status ROT. Ein Timeout ohne laufenden Test (Hänger in `init` oder `TestMain`, Bau) ist
dagegen FEHLER. Die Ausgabe nennt die hängenden Tests und zählt HÄNGT in der Summe getrennt. HÄNGT gilt nur, wenn der
Grundlauf (unveränderter Code, gleiches Paket, gleicher `timeout`) durchläuft (F-489): Der Grundlauf läuft einmal je
Kombination aus Paket und `timeout`; scheitert er am `timeout`, melden alle betroffenen Mutanten FEHLER mit
„TIMEOUT-ZU-KNAPP“ (Exit 1) — dann den `timeout` erhöhen.

Das Programm arbeitet **nie im Arbeitsbaum**: Es kopiert die Wurzel (ohne `tmp/`, `.git/`, `.claude/`, `flathub/`, `ssh/` der obersten
Ebene) nach `<wurzel>/tmp/mutanten/lauf-<Zeit>-<Zufall>/baum` (eindeutig auch bei zwei Läufen in derselben Sekunde, F-495), mutiert und testet dort mit `GOFLAGS=-trimpath -tags=novulkan,nox11`
sowie `TMPDIR`/`GOTMPDIR` unter dem Laufordner und stellt die Datei in der Kopie nach jedem Mutanten wieder her. Alte
Läufe bleiben (gitignoriert) liegen.

**Dauer:** Es gibt rund 5100 Mutanten (10.12.2026: 5117), davon rund 1860 in `./internal/ui`. Ein voller Lauf über
`internal/ui` braucht je Mutant rund 21 s, weil der Testlauf rund 49 s dauert und `-failfast` ihn beim ersten roten
Test abbricht. Mit dem Schnellweg braucht ein Mutant rund 1 s. Ein Lauf über alle Gruppen dauert also beim ersten Mal
viele Stunden; darum läuft er in der CI. Die Regel für den Sprint-Abschluss steht in `docs/qa/sprint-abschluss.md`.

**Schnellweg (ADR-0076, F-1634):**
- `go test` läuft mit `-failfast -vet=off`.
- Die gitignorierte Datei `<wurzel>/tmp/mutanten/zuordnung.json` merkt sich je Mutant die Tests, die ihn zuletzt
  getötet haben. Der Schlüssel ist Gruppe/Name plus ein Hash über `datei`, `paket`, `modul`, `tags`, `alt` und
  `neu`. Die Datei füllt sich selbst, von Hand wird nichts gepflegt.
- Gibt es einen Eintrag, laufen zuerst nur diese Tests (`-run`, Ausgabe „(Muster)“). ROT oder HÄNGT gilt dort nur, wenn
  derselbe Aufruf ohne Mutation grün ist (Grundlauf je Muster, einmal je Lauf). Sonst, und bei ÜBERLEBT oder FEHLER,
  läuft das ganze Paket (Ausgabe „(voll)“).
- Als äquivalent markierte Mutanten laufen immer voll, ebenso alle Mutanten mit `-voll`.
- Der volle Grundlauf eines Pakets läuft erst vor dem ersten vollen Mutanten.
- Die letzte Zeile zählt die Stufen. Fehlt die Zuordnung oder ist sie verloren, kostet das nur Zeit.

**Build-Cache (F-833):** Gebaut wird in einen eigenen Cache `<wurzel>/tmp/mutanten/gocache`, nicht in den des Benutzers.
`-trimpath` hält die Cache-Schlüssel über Läufe gleich (ohne trimpath stünde der wechselnde Laufordner in jedem
Schlüssel, und jeder Lauf legte alles neu ab — am 26.11.2026 116 GB und eine volle Platte). Über `cacheGrenze` (8 GiB)
leert das Programm den Cache mit `go clean -cache`, vor dem Lauf und alle `cachePruefTakt` (25) Mutanten; nutzt ein
paralleler Lauf ihn gerade (geteilte flock-Sperre `gocache.lock`), wird nicht geleert. Von Hand leeren:
`GOCACHE=$PWD/tmp/mutanten/gocache go clean -cache` in der Wurzel. Der erste Lauf nach dem Leeren baut alles neu (Gio mit
cgo, einige Minuten).

`go test` in diesem Modul legt Testordner über `t.TempDir()` an; `TMPDIR` dafür auf einen Ordner unter `tmp/` setzen. Die eigenen Tests bauen dabei die Standardbibliothek in einen frischen Cache unter `t.TempDir()` (einige Sekunden
länger, gewollt).

## Format

Je Gruppe eine Datei `*.json` mit einer Liste von Einträgen:

```json
{"name": "C1 NeuKWin ohne Präfix", "datei": "internal/capture/kwin.go", "paket": "./internal/capture",
 "alt": "fmt.Errorf(\"capture: Session-Bus: %w\", err)", "neu": "fmt.Errorf(\"Session-Bus: %w\", err)",
 "aequivalent": false, "grund": ""}
```

- `datei` relativ zur Wurzel, `paket` wie für `go test`.
- `alt` muss **genau einmal** in der Datei stehen, sonst FEHLER „Muster N-mal gefunden“. Ändert sich der Produktcode,
  fällt das hier zuerst auf: Muster an die neue Stelle anpassen, wenn die Absicht dieselbe ist.
- `neu` ersetzt `alt` (leer = Stelle streichen). Der Mutant muss kompilieren.

Optional `"timeout": "60s"` reicht `-timeout` an `go test` durch. Für Mutanten, die einen Test hängen lassen statt ihn
rot zu machen (E2/E3 der Gruppe `rescue`, F-455): sonst läuft jeder bis zum Vorgabe-Timeout von 10 Minuten. Der Wert
muss eine positive Dauer sein (`time.ParseDuration`), und unbekannte Schlüssel in den JSON-Dateien sind Fehler: beides
scheitert schon beim Laden, auch mit `-trocken` (F-478).

Optional `"tags": "probe"` hängt Build-Tags (kommagetrennt) an `novulkan,nox11` an, damit auch Pakete mit Tag gemutet
werden können (Gruppe `fernbedienung`: `./cmd/schnapp-fernbedienung` baut nur mit `probe`, F-614). Der Grundlauf läuft
einmal je Paket, `timeout` und `tags`; ungültige Namen scheitern beim Laden.

Optional `"modul": "ocr"` lässt `go test` im Unterordner mit eigenem `go.mod` laufen (Programm-Modul `ocr/`,
schnapp-ocr, F-643); `datei` bleibt relativ zur Wurzel, `paket` gilt im Modul (meist `.`). Ein `modul` außerhalb des
Baums scheitert beim Laden; der Grundlauf unterscheidet auch nach Modul.

## Äquivalente Mutanten

`"aequivalent": true` heißt: Die Änderung verändert das beobachtbare Verhalten nicht (etwa eine doppelte Bedingung
oder ein Zweig, den kein Aufrufer erreicht). Der Mutant darf überleben; `grund` nennt, warum. Wird er doch rot,
meldet das Programm es, die Markierung ist dann zu prüfen. Ein Mutant, der aus Bequemlichkeit als äquivalent
markiert wird, entwertet die Probe: im Zweifel einen Test schreiben.

## Neue Mutanten

Nach einem Befund mit Test: eine Stelle der Behebung rückgängig machen oder abschwächen, als Eintrag aufnehmen,
`-trocken` und danach `-nur` laufen lassen. Der Name trägt die F-Nummer.
