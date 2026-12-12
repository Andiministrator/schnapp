// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Andiministrator/schnapp/internal/errprefix"
	"github.com/Andiministrator/schnapp/internal/fileformat"
)

// Einstellung des automatischen Aufräumens (ADR-0016).
type Einstellung struct {
	An   bool
	Tage int // Frist in Tagen, mindestens 1
}

// Voreinstellung: an, 90 Tage.
var Voreinstellung = Einstellung{An: true, Tage: 90}

// MaxTage ist die längste einstellbare Frist (100 Jahre).
const MaxTage = 36500

// Fehler des Aufräumens.
var (
	ErrFrist              = errors.New("library: Frist muss zwischen 1 und 36500 Tagen liegen")
	ErrAnderesDateisystem = errors.New("library: Ablage und Papierkorb liegen auf verschiedenen Dateisystemen")
	ErrGeschuetzt         = errors.New("library: Datei trägt Schlagworte oder ist bearbeitet (laut Datei)")
	// ErrPapierkorbPortal: Im Flatpak fehlt das Papierkorb-Portal oder es hat die Datei nicht angenommen; sie bleibt
	// liegen (ADR-0016 Nachtrag 17).
	ErrPapierkorbPortal = errors.New("library: das Papierkorb-Portal hat die Datei nicht angenommen")
	// ErrPapierkorbSchreibschutz: Im Flatpak ist die Aufnahme nicht zum Schreiben zu öffnen (Rechte 0444, Freigabe nur
	// lesbar); das Portal verlangt einen beschreibbaren Deskriptor, sie bleibt liegen (Kritik 12.12. K-4).
	ErrPapierkorbSchreibschutz = errors.New("library: im Flatpak lassen sich nur beschreibbare Aufnahmen in den Papierkorb legen")
)

// Verschoben ist eine in den Papierkorb gelegte Aufnahme.
type Verschoben struct {
	Pfad       string // relativ zur Ablage
	Papierkorb string // absoluter Pfad der Datei im Papierkorb
}

// Uebersprungen ist eine Aufnahme, die das Aufräumen erfassen wollte, aber nicht bewegt hat.
type Uebersprungen struct {
	Pfad  string
	Grund error
}

// AufraeumErgebnis ist das Ergebnis von Aufraeumen.
type AufraeumErgebnis struct {
	Verschoben    []Verschoben
	Uebersprungen []Uebersprungen
}

// Aufraeumen legt Aufnahmen in den freedesktop-Papierkorb des Nutzers, die ohne Schlagworte, nicht bearbeitet und
// älter als e.Tage sind. Aus (e.An == false) tut nichts. Gelöscht wird nie: Verschoben wird per Umbenennen; liegt
// die Ablage auf einem anderen Dateisystem als der Papierkorb, bleibt die Aufnahme liegen und wird gemeldet.
// Vor dem Verschieben prüft die Funktion Schlagworte und Bearbeitung in der Datei selbst (der Index ist nur ein
// Cache). Danach fallen die verschobenen Aufnahmen aus dem Index.
func (b *Bibliothek) Aufraeumen(jetzt time.Time, e Einstellung) (_ AufraeumErgebnis, fehler error) {
	defer errprefix.Defer("library", &fehler)
	var erg AufraeumErgebnis
	if !e.An {
		return erg, nil
	}
	// Obergrenze: 100 Jahre. Darüber liefe time.Duration über und die Frist würde negativ — dann gingen auch
	// frische Aufnahmen in den Papierkorb (F-50).
	if e.Tage < 1 || e.Tage > MaxTage {
		return erg, ErrFrist
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.portalNeu()
	g, err := b.lade()
	if err != nil {
		return erg, err
	}
	frist := time.Duration(e.Tage) * 24 * time.Hour
	weg := map[string]bool{}
	for _, ein := range g.Eintraege {
		if len(ein.Schlagworte) > 0 || ein.Bearbeitet || jetzt.Sub(ein.Erstellt) <= frist {
			continue
		}
		v, err := b.inPapierkorb(ein, jetzt, frist)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue // Datei fehlt: Sache des Abgleichs, nicht melden
			}
			erg.Uebersprungen = append(erg.Uebersprungen, Uebersprungen{Pfad: ein.Pfad, Grund: err})
			continue
		}
		weg[ein.Pfad] = true
		erg.Verschoben = append(erg.Verschoben, v)
		_ = b.entferneVorschau(ein.Pfad) // keine Kopie im Cache zurücklassen (F-51)
	}
	if len(weg) == 0 {
		return erg, nil
	}
	// Den Index frisch lesen und unter seiner Sperre schreiben (F-686): Was ein zweiter Prozess seit dem Lesen oben
	// angehängt hat, bleibt.
	err = b.unterSperre(func() error {
		g, err := b.lade()
		if err != nil {
			return err
		}
		var rest []Eintrag
		for _, ein := range g.Eintraege {
			if !weg[ein.Pfad] {
				rest = append(rest, ein)
			}
		}
		return b.schreibeIndex(rest)
	})
	if err != nil {
		return erg, fmt.Errorf("%w: %v", ErrIndex, err)
	}
	return erg, nil
}

// inPapierkorb prüft die Datei und verschiebt sie samt .trashinfo in den Papierkorb.
func (b *Bibliothek) inPapierkorb(ein Eintrag, jetzt time.Time, frist time.Duration) (Verschoben, error) {
	quelle := filepath.Join(b.Orte.Ablage, filepath.FromSlash(ein.Pfad))
	st, err := os.Lstat(quelle)
	if err != nil {
		return Verschoben{}, err
	}
	if !st.Mode().IsRegular() {
		return Verschoben{}, fmt.Errorf("%w: keine gewöhnliche Datei", ErrPfad)
	}
	// Maßgeblich sind die Angaben der Datei selbst, nicht der Cache.
	f, err := os.Open(quelle)
	if err != nil {
		return Verschoben{}, err
	}
	gel, err := fileformat.LeseArbeitsdatei(f)
	f.Close()
	if err != nil {
		return Verschoben{}, err
	}
	if gel.Fremd {
		return Verschoben{}, ErrFremd
	}
	if len(gel.Meta.Schlagworte) > 0 || gel.Meta.Bearbeitet {
		return Verschoben{}, ErrGeschuetzt
	}
	// Auch das Alter zählt aus der Datei (Erstellt im snAP-Block, sonst Änderungszeit), nicht aus dem Index (F-54).
	erstellt := gel.Meta.Erstellt
	if erstellt.IsZero() {
		erstellt = st.ModTime()
	}
	if jetzt.Sub(erstellt) <= frist {
		return Verschoben{}, ErrGeschuetzt
	}
	return b.verschiebe(ein.Pfad, quelle, jetzt)
}

// InPapierkorb legt die Aufnahme rel (Pfad relativ zur Ablage, wie im Index) auf Wunsch des Nutzers in den
// freedesktop-Papierkorb (volle Ansicht der Bibliothek, Entf; ADR-0036 Punkt 4): ohne die Schutzregeln des Aufräumens
// (Schlagworte, Bearbeitung, Alter), sonst wie dort — nur eine reguläre Datei in der Ablage, verschoben per Umbenennen
// samt .trashinfo, rückholbar; auf einem anderen Dateisystem bleibt sie liegen (ErrAnderesDateisystem). Danach fällt sie
// aus dem Index, und ihre Vorschau wird entfernt. Die offene Aufnahme schließt die Oberfläche selbst aus. Ein Pfad,
// dessen Ordner als Verweis aus der Ablage führt, wird abgelehnt (ErrPfad, wie Speichern, F-675).
//
// Erfolg mit Warnung (F-678): Ist die Datei verschoben, aber der Index ließ sich nicht nachführen, kommt ein Fehler mit
// ErrIndex zurück und dazu das gefüllte Verschoben (Papierkorb nicht leer). Die Aufnahme liegt dann im Papierkorb; nur
// ihr Eintrag steht noch im Index, bis Abgleich ihn streicht. ErrIndex kommt nie, solange nicht verschoben ist; jeder
// andere Fehler heißt „nicht verschoben“. Der Aufrufer unterscheidet also mit errors.Is(err, ErrIndex).
func (b *Bibliothek) InPapierkorb(rel string, jetzt time.Time) (_ Verschoben, fehler error) {
	defer errprefix.Defer("library", &fehler)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.portalNeu()
	v, err := b.inPapierkorbEine(rel, jetzt)
	if err != nil {
		return Verschoben{}, err
	}
	if err := b.austragen(map[string]bool{rel: true}); err != nil {
		return v, fmt.Errorf("%w: %v", ErrIndex, err)
	}
	return v, nil
}

// InPapierkorbMehrere legt die Aufnahmen rels wie InPapierkorb in den Papierkorb, führt den Index aber einmal für alle
// nach statt je Aufnahme (F-889: Lesen und Schreiben des ganzen Index je Aufnahme machte das Wegwerfen vieler
// quadratisch). fehler hat je Eintrag von rels den Fehler des Verschiebens (nil: verschoben). Ist mindestens eine
// verschoben, der Index aber nicht nachgeführt, trägt indexFehler ErrIndex (Erfolg mit Warnung wie bei InPapierkorb,
// F-678); sonst nil. Doppelte Pfade in rels zählen beim zweiten Mal als fehlend (os.ErrNotExist).
func (b *Bibliothek) InPapierkorbMehrere(rels []string, jetzt time.Time) (fehler []error, indexFehler error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.portalNeu()
	fehler = make([]error, len(rels))
	weg := make(map[string]bool, len(rels))
	for i, rel := range rels {
		if _, err := b.inPapierkorbEine(rel, jetzt); err != nil {
			fehler[i] = errprefix.Wrap("library", err)
			continue
		}
		weg[rel] = true
	}
	if len(weg) == 0 {
		return fehler, nil
	}
	if err := b.austragen(weg); err != nil {
		return fehler, errprefix.Wrap("library", fmt.Errorf("%w: %v", ErrIndex, err))
	}
	return fehler, nil
}

// inPapierkorbEine prüft rel und verschiebt die Aufnahme samt .trashinfo in den Papierkorb, entfernt ihre Vorschau,
// lässt den Index aber stehen. Läuft unter b.mu.
func (b *Bibliothek) inPapierkorbEine(rel string, jetzt time.Time) (Verschoben, error) {
	if !(Eintrag{Pfad: rel, Breite: 1, Hoehe: 1}).gueltig() {
		return Verschoben{}, fmt.Errorf("%w: %q", ErrPfad, rel)
	}
	quelle := filepath.Join(b.Orte.Ablage, filepath.FromSlash(rel))
	st, err := os.Lstat(quelle)
	if err != nil {
		return Verschoben{}, err
	}
	// Auch die Ordner auf dem Weg dürfen nicht aus der Ablage hinausführen (Monatsordner als Verweis, F-675).
	if echt, ok := b.Relativ(quelle); !ok || echt != rel {
		return Verschoben{}, fmt.Errorf("%w: %q", ErrPfad, rel)
	}
	if !st.Mode().IsRegular() {
		return Verschoben{}, fmt.Errorf("%w: keine gewöhnliche Datei", ErrPfad)
	}
	v, err := b.verschiebe(rel, quelle, jetzt)
	if err != nil {
		return Verschoben{}, err
	}
	_ = b.entferneVorschau(rel) // keine Kopie im Cache zurücklassen (F-51)
	return v, nil
}

// austragen streicht die Einträge der Pfade weg aus dem Index, in einem Lesen-Ändern-Schreiben unter der Sperre des
// Index, gegen einen zweiten Prozess (F-686). Läuft unter b.mu.
func (b *Bibliothek) austragen(weg map[string]bool) error {
	return b.unterSperre(func() error {
		g, err := b.lade()
		if err != nil {
			return err
		}
		var rest []Eintrag
		for _, ein := range g.Eintraege {
			if !weg[ein.Pfad] {
				rest = append(rest, ein)
			}
		}
		return b.schreibeIndex(rest)
	})
}

// verschiebe legt die Datei quelle (Aufnahme rel) samt .trashinfo in den Papierkorb. Läuft unter b.mu.
//
// Liegt die Ablage auf einem anderen Dateisystem als der Papierkorb im Heim (eingestellter Ordner auf einer zweiten
// Platte, ADR-0016 Nachtrag 16 Punkt 6, F-1754), nimmt Schnapp den Papierkorb an der Wurzel jenes Dateisystems nach
// der freedesktop-Spezifikation ($topdir/.Trash/$uid, sonst $topdir/.Trash-$uid). Geht auch das nicht (etwa keine
// Schreibrechte an der Wurzel), bleibt die Aufnahme liegen: ErrAnderesDateisystem.
func (b *Bibliothek) verschiebe(rel, quelle string, jetzt time.Time) (Verschoben, error) {
	// Im Flatpak immer über das Papierkorb-Portal (ADR-0016 Nachtrag 17, F-1797): Der Papierkorb der Sandbox ist eine
	// eigene Einhängung, die der Desktop nicht zeigt, und Freigaben sind eigene Einhängungen (F-1786).
	if imSandkasten(os.Getenv) {
		// Hat das Portal in diesem Lauf schon versagt (fehlt, Frist, Ablehnung), nicht je Aufnahme erneut warten
		// (Kritik 12.12. K-5): Die übrigen bleiben liegen.
		if b.portalAus || b.portalVerbraucht >= portalZeit {
			b.portalAus = true
			return Verschoben{}, ErrPapierkorbPortal
		}
		beginn := portalUhr()
		portalFehler, err := ueberPortal(quelle)
		b.portalVerbraucht += portalUhr().Sub(beginn)
		if portalFehler {
			b.portalAus = true
		}
		if err != nil {
			return Verschoben{}, err
		}
		return Verschoben{Pfad: rel}, nil
	}
	v, err := b.verschiebeIn(b.Orte.Papierkorb, "", rel, quelle, jetzt)
	if !errors.Is(err, ErrAnderesDateisystem) {
		return v, err
	}
	korb, wurzel, kerr := datentraegerKorb(quelle)
	if kerr != nil {
		return Verschoben{}, datentraegerFehler(kerr)
	}
	return b.verschiebeIn(korb, wurzel, rel, quelle, jetzt)
}

// verschiebeIn legt quelle in den Papierkorb korb. wurzel leer: der Papierkorb im Heim, Path in der .trashinfo
// absolut; sonst die Wurzel des Dateisystems, zu der Path relativ steht (freedesktop: so bleibt ein Datenträger
// unter anderem Einhängepunkt rückholbar).
func (b *Bibliothek) verschiebeIn(korb, wurzel, rel, quelle string, jetzt time.Time) (Verschoben, error) {
	dateien := filepath.Join(korb, "files")
	infos := filepath.Join(korb, "info")
	for _, o := range []string{korb, dateien, infos} {
		if err := os.MkdirAll(o, rechteOrdner); err != nil {
			return Verschoben{}, err
		}
		// Auf dem Datenträger auch files und info: echte eigene Ordner, kein Verweis (F-1766).
		if wurzel != "" {
			if err := korbOrdnerSicher(o); err != nil {
				return Verschoben{}, datentraegerFehler(err)
			}
		}
	}
	absolut, err := filepath.Abs(quelle)
	if err != nil {
		return Verschoben{}, err
	}
	basis := filepath.Base(quelle)
	stamm, endung := strings.TrimSuffix(basis, filepath.Ext(basis)), filepath.Ext(basis)
	pfad := absolut
	if wurzel != "" {
		// Die Wurzel ist aufgelöst (datentraegerKorb); der Pfad der Datei wird es hier auch, sonst passte er nicht.
		echt, err := filepath.EvalSymlinks(filepath.Dir(absolut))
		if err != nil {
			return Verschoben{}, err
		}
		r, err := filepath.Rel(wurzel, filepath.Join(echt, filepath.Base(absolut)))
		if err != nil || r == ".." || strings.HasPrefix(r, "../") {
			return Verschoben{}, ErrAnderesDateisystem // Datei nicht unter der Wurzel ihres Dateisystems
		}
		pfad = r
	}
	pfadUrl := (&url.URL{Path: pfad}).EscapedPath()
	inhalt := "[Trash Info]\nPath=" + pfadUrl + "\nDeletionDate=" + jetzt.In(b.Zone).Format("2006-01-02T15:04:05") + "\n"
	// Nach der freedesktop-Spezifikation reserviert die .trashinfo den Namen: zuerst exklusiv anlegen (O_EXCL),
	// dann die Datei verschieben. So überschreibt Schnapp keinen Eintrag, den ein anderes Programm gleichzeitig
	// anlegt (F-53).
	name, infoPfad := basis, ""
	for n := 2; ; n++ {
		kandidat := filepath.Join(infos, name+".trashinfo")
		_, belegt := os.Lstat(filepath.Join(dateien, name))
		if errors.Is(belegt, fs.ErrNotExist) {
			f, err := os.OpenFile(kandidat, os.O_WRONLY|os.O_CREATE|os.O_EXCL, rechteDatei)
			if err == nil {
				_, err = io.WriteString(f, inhalt)
				if err == nil {
					err = f.Sync()
				}
				if cerr := f.Close(); err == nil {
					err = cerr
				}
				if err != nil {
					entferneEigeneInfo(infos, kandidat)
					return Verschoben{}, err
				}
				infoPfad = kandidat
				break
			}
			if !errors.Is(err, fs.ErrExist) {
				return Verschoben{}, err
			}
		}
		if n > 10000 {
			return Verschoben{}, errors.New("library: kein freier Name im Papierkorb")
		}
		name = fmt.Sprintf("%s-%d%s", stamm, n, endung)
	}
	ziel := filepath.Join(dateien, name)
	if err := umbenenne(quelle, ziel); err != nil {
		// Verschieben gescheitert: nur die eben selbst angelegte Reservierung zurücknehmen; die Aufnahme bleibt liegen.
		entferneEigeneInfo(infos, infoPfad)
		if errors.Is(err, syscall.EXDEV) {
			return Verschoben{}, ErrAnderesDateisystem
		}
		return Verschoben{}, err
	}
	return Verschoben{Pfad: rel, Papierkorb: ziel}, nil
}

// PortalPapierkorb legt im Flatpak die Datei hinter dem Deskriptor fd (zum Schreiben offen) in den Papierkorb des
// Desktops: org.freedesktop.portal.Trash, gesetzt beim Start von cmd/schnapp (portal.InDenPapierkorb mit Frist). nil:
// kein Portal angebunden, im Flatpak bleibt dann jede Aufnahme liegen (ErrPapierkorbPortal).
var PortalPapierkorb func(fd int) error

// portalZeit ist die Zeit, die ein Lauf (Aufräumen, Wegwerfen) dem Portal insgesamt in Rufen gibt (gemessen um
// ueberPortal, ohne das Lesen der Kandidaten, Verify S21 V-1). Ist sie verbraucht, geht keine weitere Aufnahme ans
// Portal. Mit der Frist eines Rufs (10 s, cmd/schnapp) verbringt ein Lauf unter mu so höchstens
// etwa 15 s in Portal-Rufen, so lange, wie das Speichern beim Beenden wartet (ADR-0020 Nachtrag 2; Kritik S21 K-3);
// das Lesen der Kandidaten beim Aufräumen kommt dazu wie außerhalb des Flatpaks (Verify 2 S21 W-4). Ein Ruf dauert sonst Millisekunden.
const portalZeit = 5 * time.Second

// portalUhr misst die Dauer der Portal-Rufe; Naht für Tests.
var portalUhr = time.Now

// portalNeu beginnt einen Lauf: Das Portal gilt wieder als verfügbar (Kritik 12.12. K-5), die Zeitgrenze beginnt neu.
// Läuft unter b.mu.
func (b *Bibliothek) portalNeu() {
	b.portalAus = false
	b.portalVerbraucht = 0
}

// ueberPortal öffnet quelle zum Schreiben, ohne einem Verweis zu folgen, prüft am offenen Deskriptor, dass es eine
// gewöhnliche Datei ist, und reicht ihn an PortalPapierkorb. Jeder Fehler des Portals heißt ErrPapierkorbPortal ohne
// Zusatz (die Oberfläche hängt den Text hinter einem Fehlerwert an, F-1779). Ist die Datei nicht zum Schreiben zu
// öffnen, kommt ErrPapierkorbSchreibschutz (K-4). Meldet das Portal Erfolg, muss die Datei weg sein, sonst
// ErrPapierkorbPortal (K-3). portalFehler: Das Portal selbst hat versagt (fehlt, Frist, Ablehnung), nicht die eine
// Datei; dann versucht der Lauf es nicht weiter (K-5).
func ueberPortal(quelle string) (portalFehler bool, err error) {
	if PortalPapierkorb == nil {
		return true, ErrPapierkorbPortal
	}
	f, err := os.OpenFile(quelle, os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		if errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EROFS) {
			return false, ErrPapierkorbSchreibschutz
		}
		return false, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return false, err
	}
	if !st.Mode().IsRegular() {
		return false, fmt.Errorf("%w: keine gewöhnliche Datei", ErrPfad)
	}
	if err := PortalPapierkorb(int(f.Fd())); err != nil {
		// Die Frist bricht nur unseren Ruf ab; das Portal kann die Datei trotzdem schon weggeworfen haben. Ist sie weg,
		// gilt sie als verschoben, damit Index und Vorschau nicht stehen bleiben (Kritik S21 K-7).
		if _, lerr := os.Lstat(quelle); errors.Is(lerr, fs.ErrNotExist) {
			return true, nil
		}
		return true, ErrPapierkorbPortal
	}
	// Ein Erfolg von außen wird nachgeprüft: Liegt die Datei noch da, gilt sie nicht als weggeworfen, und Index und
	// Vorschau bleiben (K-3).
	if _, err := os.Lstat(quelle); !errors.Is(err, fs.ErrNotExist) {
		return false, ErrPapierkorbPortal
	}
	return false, nil
}

// entferneEigeneInfo löscht eine .trashinfo, die dieser Lauf eben selbst exklusiv angelegt hat (Reservierung
// zurücknehmen). Nur Dateien im info-Ordner mit der Endung .trashinfo.
func entferneEigeneInfo(infos, pfad string) {
	if pfad != "" && filepath.Dir(pfad) == filepath.Clean(infos) && strings.HasSuffix(pfad, ".trashinfo") {
		os.Remove(pfad)
	}
}
