// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Fensterwerte der Bedienung (Pixel des Fensterpuffers, unabhängig vom Zoom).
const (
	// Toleranz für Treffer auf Objekte und Griffe.
	Toleranz = 6.0
	// Rand beim Einpassen.
	Rand = 24.0
	// Ab dieser Strecke ist ein Druck ein Ziehen (darunter ein Klick).
	Ziehschwelle = 3.0
)

// Taste unterscheidet die Maustaste beim Drücken.
type Taste int

const (
	TastePrimaer Taste = iota // links: auswählen, verschieben, Griffe; auf leerer Fläche verschieben der Ansicht
	TasteMitte                // Mitte: Ansicht verschieben
)

type zugArt int

const (
	keinZug zugArt = iota
	zugObjekt
	zugGriff
	zugAnsicht
	zugNeu  // neues Objekt mit einem Zeichenwerkzeug (ADR-0021)
	zugText // Texteingabe: läuft über Druck und Loslassen hinaus bis Bestätigen oder Abbrechen
	// zugZuschnitt: Griff oder Kante des Zuschnittrahmens (Werkzeug Zuschneiden, ADR-0023 Nachtrag 5); der Rahmen
	// steht in rahmenA/rahmenB, der Griff in griff.
	zugZuschnitt
	// zugRahmen: Rahmen der Mehrfachauswahl auf freier Fläche im Bild (ADR-0039 Punkt 2, mehrfach.go).
	zugRahmen
	// zugMehrere: gemeinsames Verschieben der gewählten Objekte (ADR-0039 Punkt 3).
	zugMehrere
	// zugDrehen: Ziehen am Drehgriff (ADR-0062 Punkt 5, drehung.go).
	zugDrehen
	// zugBereich: Aufziehen, Griff oder Verschieben des Bereichs (Werkzeug Bereich, ADR-0063, bereich.go).
	zugBereich
)

// Sitzung ist der Zustand des Editors ohne Gio (ADR-0020 Punkt 2): Dokument, Abbildung, Auswahl und laufender Zug.
// Alle Punkte kommen in Fensterkoordinaten. Änderungen am Dokument laufen über dessen Züge und Befehle, damit
// Rückgängig sie als je eine Änderung kennt.
type Sitzung struct {
	D   *document.Dokument
	Abb Abbildung
	// offen ist beim Zuschneiden und Stauchen der gezogene, noch nicht übernommene Rahmen (ADR-0023 Nachtrag 23).
	offen offenerRahmen
	// bildFarben merkt die Farben „Aus dem Bild“ (ADR-0021 Nachtrag 29 Punkt 6).
	bildFarben bildFarbenMerker
	// Auswahl ist die Kennung des ausgewählten Objekts, 0 = keins.
	Auswahl int
	// Werkzeug ist das aktive Werkzeug; Wechsel über SetzeWerkzeug (bestätigt eine Texteingabe).
	Werkzeug Werkzeug
	// Stil gilt für neue Objekte; Farbe über SetzeFarbe (färbt auch die Auswahl um).
	Stil Stil
	// Umschalt: Die Umschalttaste ist gedrückt (die Oberfläche setzt es je Zeigerereignis): Pfeil rastet auf 45°,
	// Kasten wird ein Quadrat.
	Umschalt bool
	// Strg: Strg ist gedrückt (je Zeigerereignis wie Umschalt). Nur das Werkzeug Bereich liest es: Strg beim Beginn eines
	// Zugs fügt einen Teil zum stehenden Bereich hinzu (ADR-0063 Punkt 2, Nachtrag 7).
	Strg bool

	// Einrasten (einrasten.go, ADR-0021 Nachtrag 12): alt = Alt gedrückt, einrastenAus = Menüschalter, linien = die
	// Linien, an denen der laufende Zug einrastet.
	alt, einrastenAus bool
	// navigatorAus: Menüschalter Ansicht → „Navigator“ (navigator.go, ADR-0031 Nachtrag 9); Nullwert = eingeschaltet.
	navigatorAus bool
	linien       []Hilfslinie
	zugOrt       document.Punkt // Fensterpunkt des letzten Ziehens (AltTaste rechnet den Zug dort neu)

	gespeichert uint64 // Verlaufsstand beim Öffnen oder letzten Speichern (F-109)
	// verwerfen: Speichern beim Schließen ist bei diesem Stand gescheitert; eine weitere Schließen-Anfrage ohne neue
	// Änderung verwirft ihn (F-107).
	verwerfen    bool
	verwerfenBei uint64

	fenster    image.Point
	eingepasst bool // Abbildung folgt der Fenstergröße, bis der Nutzer zoomt oder verschiebt
	zug        zugArt
	griff      GriffArt
	start      document.Punkt  // Fensterpunkt beim Drücken
	startObj   document.Objekt // Objekt beim Drücken (ZieheGriff/Verschiebe wirken immer darauf)
	startAbb   Abbildung
	bewegt     bool
	neuArt     Werkzeug         // Werkzeug beim Beginn eines zugNeu
	neuID      int              // Kennung des neuen Objekts im Zug, 0 = noch nicht angelegt (unter der Ziehschwelle)
	freiRoh    []document.Punkt // rohe Punkte eines Freihand-Zugs (Original, ADR-0049 Punkt 3)
	textID     int              // Kennung des Texts in der Eingabe
	textNeu    bool             // die Eingabe gilt einem neuen Text (Abbrechen entfernt ihn)
	// textVor ist ein vorhandener Text beim Beginn der Eingabe: Das Bestätigen hält einen gedrehten an der gedrehten
	// Ecke seines Schilds fest (document.MitFesterEcke, F-1385).
	textVor document.Objekt
	// spitzeStandard: die neue Sprechblase der Eingabe hat die Standard-Spitze eines Klicks ohne Zug, gerechnet für den
	// leeren Text; das Bestätigen rechnet sie neu, wenn sie nicht mehr gezeichnet wird (ADR-0051 Nachtrag 3 Punkt 7).
	spitzeStandard bool
	// textZieht: Der Druck, der eben einen neuen Text gesetzt hat, wird noch gehalten; Ziehen macht ein Textfeld daraus
	// (ADR-0021 Nachtrag 30 Punkt 2). Loslassen beendet es.
	textZieht bool
	// farbAlpha merkt je Werkzeug und Feld die Deckkraft vor dem Ausschalten per Kästchen (ADR-0031 Nachtrag 17 Punkt 3).
	farbAlpha map[farbAlphaSchluessel]uint8
	pan       bool      // mittlere Taste verschiebt die Ansicht, während die Texteingabe weiterläuft (F-154)
	leertaste bool      // Leertaste gehalten: ein Druck verschiebt die Ansicht (ADR-0039 Nachtrag 1, SetzeLeertaste)
	lupenTeil LupenTeil // beim Verschieben einer Lupe: Quelle, Ziel oder beide (ADR-0033 Punkt 8)
	abgelehnt Ablehnung
	// setterAbgelehnt zählt Setter der Leiste, die abgelehnt wurden, weil ein Objekt das sichtbare Bild verlassen hätte
	// (F-1395); die Oberfläche meldet jede neue Ablehnung (SetterAbgelehnt).
	setterAbgelehnt uint64

	// Farbwahl (ADR-0021 Nachtrag 9, farbwahl.go)
	hsv          HSV  // gemerkter Farbton der Fläche
	hsvGemerkt   bool // hsv gilt, solange er zur aktuellen Farbe passt
	farbZug      bool // in Farbfläche oder Regler wird gezogen
	breiteZug    bool // am Regler der Strichstärke wird gezogen (breitezug.go)
	breiteZugObj bool // ... und das gewählte Objekt ändert sich mit
	breiteZugVor uint64
	// schattenZugText: Text der Eingabe vor dem Ziehen an einem Schattenregler (Abbruch stellt ihn her, Kritik K-1 #363b);
	// nil: kein Schattenzug in der Texteingabe.
	schattenZugText document.Objekt
	farbZugObjekt   bool // der Farbzug läuft als Zug des Dokuments am gewählten Objekt
	farbZugVor      uint64
	// breiteZugEffekt und farbZugEffekt: der Regler- bzw. Farbzug läuft als Zug des Dokuments über die Bildeffekte
	// (ADR-0060 Nachtrag 7 Punkt 4, bildeffekteleiste.go); er beginnt bei breiteZugVor bzw. farbZugVor.
	breiteZugEffekt bool
	farbZugEffekt   bool
	farbZugFeld     Farbfeld // Farbziel eines Farbzugs über die Bildeffekte, fest ab dem Beginn (Kritik K-1)
	// effektFeld ist das Farbziel der Bildeffekte (FeldRahmen, FeldBildschatten), das zuletzt gewählt wurde; der
	// Nullwert heißt keines (ADR-0060 Nachtrag 7 Punkt 3). effekteAbgelehnt: die letzte Änderung der Bildeffekte lag
	// über dem Budget (EffekteAbgelehnt holt es ab).
	effektFeld       Farbfeld
	effekteAbgelehnt bool
	// EffektePassen prüft Bildeffekte gegen das Budget des Renderers (ADR-0060 Nachtrag 7 Punkt 5; die Oberfläche setzt
	// render.EffektePassen); nil: keine Prüfung.
	EffektePassen func(g image.Point, skala document.Skala, alt, neu document.Bildeffekte) bool
	farbZugText   document.Objekt // Text der Eingabe vor dem Farbzug (Abbruch stellt ihn her, Verify V-3)
	// mehrZug: die beteiligten Objekte beim Beginn eines Regler- oder Farbzugs über mehrere gewählte (ADR-0039
	// Nachtrag 4, mehrfachstil.go), nil sonst; schattenZugBasis ist der Schatten der Leiste beim Beginn eines solchen
	// Schattenzugs (geändert wird, was davon abweicht).
	mehrZug          []document.Objekt
	schattenZugBasis document.Schatten
	schattenZugTeile schattenTeil // im laufenden Schattenzug über mehrere schon gezogene Bestandteile (F-947)
	zuletzt          []color.NRGBA
	pipette          bool // der nächste Klick ins Bild nimmt eine Farbe auf
	// Stil je Werkzeug (ADR-0041, werkzeugstil.go; davor nur das Farbpaar, ADR-0021 Nachtrag 11): paarW ist das
	// Werkzeug, dessen Stil in Stil steht; stile hält die Stile der anderen Werkzeuge; feld ist das gewählte Farbfeld
	// (wirksam nur mit Füllung, AktivesFeld).
	paarW Werkzeug
	stile map[Werkzeug]Stil
	// stilFaktor ist der Faktor, zu dem die Stile gerechnet sind; ändert sich der des Dokuments (Zuschnitt, Stauchen,
	// Rückgängig), rechnet stileAngleichen alle Stile um (F-927, F-934).
	stilFaktor float64
	// zugStil ist der Stil eines Werkzeugs vor einem Regler- oder Farbzug; ein Abbruch stellt ihn her (F-931).
	zugStil zugStilStand
	feld    Farbfeld
	// feldSchattenID ist das Objekt (0: der Stand des Werkzeugs), für das das Feld Schatten gewählt wurde: Ein anderes
	// erbt es nicht (Kritik K-2 #363b).
	feldSchattenID int
	// eigene sind die eigenen Schnellstile aller Arten in der Reihenfolge der Datei (schnellstile.go, ADR-0037).
	eigene []Schnellstil
	// Schwärzen (ADR-0022): Rahmen in Ansichtspunkten, solange gezogen wird.
	rahmen           bool
	rahmenA, rahmenB document.Punkt
	ersatzArt        SchwaerzArt // gewollte Art des letzten Rahmens, der zu schmal war und geschwärzt wurde (sonst Schwarz)
	rahmenZuKlein    bool        // letzter Schwärzungsrahmen lag unter der Mindestgröße und tat nichts (F-227)
	bildAenderung    uint64      // zählt Änderungen am Ansichtsbild: Schwärzungen, Zuschnitt, Streifen
	ansichtMeldung   AnsichtMeldung
	randVerborgenNeu int // zur Meldung AnsichtRandVerborgen: neu verborgene Beschriftungen im Rand (F-1483)
	// hg ist das Speichern im Hintergrund (hintergrund.go, ADR-0020 Nachtrag 6).
	hg hintergrund
	// ruht: Das Bearbeiten ruht von außen, ohne dass gespeichert wird (die Oberfläche lädt eine andere Aufnahme,
	// ADR-0036 Ergänzung 6, F-652, F-653); siehe SetzeRuhe.
	ruht bool
	// tb ist der Bereichsmodus „Text aus dem Bild kopieren“ (textbereich.go, ADR-0035 Punkt 5).
	tb textBereich
	// mf ist die Mehrfachauswahl (mehrfach.go, ADR-0039).
	mf mehrfach
	// Drehgriff (drehung.go, ADR-0062 Punkt 5): Abstand über dem Auswahlrahmen in Fensterpixeln (0: DrehgriffDp),
	// Winkel des Zeigers um die Mitte beim Druck und der Winkel des Objekts im laufenden Zug (Fußzeile).
	drehAbstand, drehStart, drehWinkel float64
	// drehMehr ist der Zug am Drehgriff mehrerer gewählter (ADR-0062 Nachtrag 6): Stand beim Druck, gemeinsame Mitte
	// und Rahmen; gilt nur, solange zug == zugDrehen (bei einem einzelnen Objekt mit Winkel nil, bei einem einzelnen Punkt-Objekt gesetzt, ADR-0062 Nachtrag 11).
	drehMehr *drehMehrZug
	// ber ist der Bereich des Werkzeugs Bereich, berForm die Form neuer Bereiche (bereich.go, ADR-0063 Punkt 2).
	ber     bereichZustand
	berForm BereichForm
	// berFormMerker hält die Form eines mehrteiligen Bereichs im Original (bereich_teile.go): Leiste und Menüs fragen
	// sie in jedem Bild ab.
	berFormMerker bereichFormMerker
	// vl ist die Form im Aufbau des Werkzeugs Vieleck (vieleck.go, ADR-0065 Punkt 3).
	vl vieleckAufbau
}

// NeueSitzung beginnt mit eingepasster Ansicht, ohne Auswahl, mit dem Werkzeug Auswählen und dem Standardstil.
func NeueSitzung(d *document.Dokument) *Sitzung {
	return &Sitzung{D: d, Abb: Abbildung{Zoom: 1}, eingepasst: true, gespeichert: d.Stand(),
		Stil: StilMitFaktor(d.KantenFaktor()), stilFaktor: float64(max(1, d.KantenFaktor()))}
}

// Geaendert meldet, ob der Verlaufsstand vom gespeicherten abweicht (F-109): Rückgängig bis zum gespeicherten Stand
// ist wieder „ungeändert“; ein laufender Zug zählt erst, wenn er losgelassen ist.
func (s *Sitzung) Geaendert() bool { return s.D.Stand() != s.gespeichert }

// SetzeFenster meldet die Fenstergröße. Solange der Nutzer nicht selbst gezoomt oder verschoben hat, wird neu
// eingepasst (der erste Frame kommt unter Wayland oft in falscher Größe).
func (s *Sitzung) SetzeFenster(g image.Point) {
	s.fenster = g
	if s.eingepasst && !s.Zieht() {
		s.Abb = s.einpassAbb()
	}
}

// Einpassen zeigt die ganze Ansicht im Fenster (Strg+0).
func (s *Sitzung) Einpassen() {
	if s.Zieht() {
		return // während eines Zugs bliebe der Startpunkt in der alten Abbildung (Kritik A-6)
	}
	s.eingepasst = true
	s.Abb = s.einpassAbb()
}

// einpassAbb ist die Abbildung, die die Bildfläche mit Bildeffekten (EffektFlaeche, ADR-0060 Punkt 9) mittig ins
// Fenster passt.
func (s *Sitzung) einpassAbb() Abbildung {
	f := s.EffektFlaeche()
	a := Einpassen(f.Size(), s.fenster, Rand)
	a.Versatz = a.Versatz.Minus(document.Pt(float64(f.Min.X), float64(f.Min.Y)).Mal(a.Zoom))
	return a
}

// zuschnittModus meldet, ob die Leinwand die Vollansicht zeigt (Werkzeug Zuschneiden, ADR-0023 Nachtrag 5).
func (s *Sitzung) zuschnittModus() bool { return s.Werkzeug == WerkzeugZuschneiden }

// Bildflaeche ist das gezeigte Bild in Ansichtskoordinaten: sonst die Ansicht, beim Zuschneiden die Vollansicht
// (ganzes Original, dieselben Streifen), in der die Ansicht bei VollVersatz liegt (ADR-0023 Nachtrag 5).
func (s *Sitzung) Bildflaeche() image.Rectangle {
	if !s.zuschnittModus() {
		return image.Rectangle{Max: s.D.Groesse()}
	}
	v := s.D.VollVersatz()
	return image.Rectangle{Max: s.D.VollGroesse()}.Sub(v)
}

// Leinwandbild liefert die Pixel der Bildfläche (ohne Objekte); die Oberfläche legt sie bei Bildflaeche().Min ab.
func (s *Sitzung) Leinwandbild() *image.NRGBA {
	if s.zuschnittModus() {
		return s.D.VollAnsichtsbild()
	}
	return s.D.Ansichtsbild()
}

// EinsZuEins zeigt die Ansicht 1:1 um die Fenstermitte (Strg+1).
func (s *Sitzung) EinsZuEins() {
	if s.Zieht() {
		return
	}
	s.eingepasst = false
	s.Abb = s.Abb.Eins(document.Pt(float64(s.fenster.X)/2, float64(s.fenster.Y)/2))
}

// ZoomStufen sind die Stufen der Zoom-Liste in der Fußzeile in Prozent (ADR-0031 Nachtrag 3); Einpassen steht dort
// zusätzlich als eigener Eintrag.
var ZoomStufen = []int{25, 50, 100, 200, 400}

// SetzeZoom zeigt die Ansicht mit prozent um die Fenstermitte (Zoom-Liste der Fußzeile), wie EinsZuEins für 100 %.
// Außerhalb von [MinZoom, MaxZoom] oder während eines Zugs geschieht nichts.
func (s *Sitzung) SetzeZoom(prozent int) {
	z := float64(prozent) / 100
	if s.Zieht() || z < MinZoom || z > MaxZoom {
		return
	}
	s.eingepasst = false
	s.Abb = s.Abb.ZoomUm(document.Pt(float64(s.fenster.X)/2, float64(s.fenster.Y)/2), z/s.Abb.Zoom)
}

// Eingepasst meldet, ob die Ansicht dem Fenster folgt (Einpassen; Haken in der Zoom-Liste).
func (s *Sitzung) Eingepasst() bool { return s.eingepasst }

// Scrollen zoomt zum Zeiger: dy < 0 vergrößert (Rad nach oben). Ein Rastschritt (dy = ±1) ändert um 10 %.
func (s *Sitzung) Scrollen(p document.Punkt, dy float64) {
	if dy == 0 || math.IsNaN(dy) || math.IsInf(dy, 0) || s.Zieht() {
		return
	}
	s.eingepasst = false
	s.Abb = s.Abb.ZoomUm(p, math.Pow(1.1, -math.Max(-10, math.Min(10, dy))))
}

// original rechnet einen Fensterpunkt ins Original um.
func (s *Sitzung) original(p document.Punkt) document.Punkt {
	return s.D.ZuOriginal(s.Abb.ZuAnsicht(p))
}

// toleranz ist die Fenster-Toleranz in Pixeln des Originals.
func (s *Sitzung) toleranz() float64 { return Toleranz / s.Abb.Zoom }

// Druecken beginnt einen Zug: an einem Griff des ausgewählten Objekts, mit einem Zeichenwerkzeug ein neues Objekt
// (ADR-0021), sonst an einem Objekt (wählt es aus) oder auf leerer Fläche bzw. mit der mittleren Taste an der Ansicht.
// Eine laufende Texteingabe wird vorher bestätigt. Während eines Zugs ist ein weiterer Druck wirkungslos, ebenso
// während des Speicherns (F-280).
func (s *Sitzung) Druecken(p document.Punkt, t Taste) {
	s.stileAngleichen() // neue Objekte nehmen s.Stil: zum aktuellen Faktor (F-934)
	s.druecken(p, t, s.leertaste && s.zug != zugText)
}

// druecken ist Druecken; leertaste sagt, ob eine gehaltene Leertaste den Druck zum Verschieben der Ansicht macht. Der
// Aufrufer entscheidet das vor jeder Änderung (Doppelklick bestätigt vorher eine Texteingabe, F-914).
func (s *Sitzung) druecken(p document.Punkt, t Taste, leertaste bool) {
	if s.gesperrt() {
		return
	}
	s.abgelehnt, s.ersatzArt, s.rahmenZuKlein, s.ansichtMeldung = AblehnungKeine, SchwaerzSchwarz, false, AnsichtKeine
	s.textZieht = false // ein verlorenes Loslassen (Zeiger-Cancel) zieht kein Textfeld weiter
	if s.pan {
		return
	}
	if leertaste && t == TastePrimaer {
		// Leertaste+Ziehen verschiebt die Ansicht in jedem Werkzeug, wie die mittlere Taste (ADR-0039 Nachtrag 1).
		t = TasteMitte
	}
	if t == TasteMitte && s.zug == zugText {
		// Die mittlere Taste verschiebt nur die Ansicht, die Texteingabe läuft weiter (ADR-0021 Punkt 1, F-154).
		s.pan, s.start, s.bewegt, s.startAbb = true, p, false, s.Abb
		return
	}
	if s.pipette && t == TastePrimaer && !s.farbZug && (s.zug == keinZug || s.zug == zugText) {
		// Pipette (ADR-0021 Nachtrag 9 Punkt 5): der Klick nimmt eine Farbe auf und trifft kein Objekt.
		s.pipetteKlick(p)
		return
	}
	if s.textBereichDruck(p, t) { // Bereichsmodus „Text aus dem Bild kopieren“ (ADR-0035)
		return
	}
	bestaetigt := s.textBestaetigen() // ein Druck lässt einen offenen Rahmen stehen: er kann ihn nachziehen (ADR-0023 Nachtrag 23)
	if s.zug != keinZug || s.D.ZugLaeuft() {
		return
	}
	s.start, s.bewegt, s.startAbb = p, false, s.Abb
	if t == TasteMitte {
		s.zug = zugAnsicht
		return
	}
	q := s.original(p)
	// Drehgriff vor den Griffen (ADR-0062 Punkt 5); nicht mit dem Druck, der eben eine Texteingabe bestätigt hat: In
	// der Eingabe war kein Drehgriff zu sehen (F-1386).
	if s.Werkzeug == WerkzeugBereich { // ohne Objekte, Griffe der Objekte und Drehgriff (ADR-0063)
		s.bereichDruck(p)
		return
	}
	if s.Werkzeug == WerkzeugVieleck && s.VieleckLaeuft() {
		// Form im Aufbau (ADR-0065 Punkt 3): jeder Druck im Bild ist die nächste Ecke, vor Drehgriff und Griffen.
		if s.imBild(p) {
			s.beginneNeu(q)
		}
		return
	}
	if !bestaetigt && s.beginneDrehen(p) {
		return
	}
	if sel, ok := s.D.Objekt(s.Auswahl); ok && !ohneGriffe(s.Werkzeug) && sel.Ebenenwerte().Bearbeitbar() {
		if art, ok := griffTrefferIn(s.D, sel, q, s.toleranz()); ok && s.seitengriffGilt(sel, art, q) && s.D.BeginneZug(sel.Kennung()) == nil {
			s.zug, s.griff, s.startObj = zugGriff, art, sel
			return
		}
	}
	if s.Werkzeug == WerkzeugZuschneiden {
		if art, ok := s.zuschnittGriff(p); ok {
			s.zug, s.griff, s.neuArt, s.rahmen = zugZuschnitt, art, WerkzeugZuschneiden, true
			s.rahmenA, s.rahmenB = s.zuschnittBasis()
			return
		}
	}
	if s.Werkzeug != WerkzeugAuswahl {
		// Ein neues Objekt beginnt nur im sichtbaren Bild (F-150); daneben passiert nichts. Griffe des ausgewählten
		// Objekts sind oben schon vorgegangen und bleiben auch im Rand greifbar.
		if s.imBild(p) {
			s.beginneNeu(q)
		}
		return
	}
	if id, ok := s.treffer(q); ok { // Verborgenes ist nicht zu greifen (ADR-0023 Punkt 7)
		if s.Umschalt { // Umschalt+Klick nimmt hinzu oder heraus (ADR-0039 Punkt 2), mit seiner Gruppe (ADR-0044)
			s.schalteGruppe(id)
			return
		}
		if s.IstGewaehlt(id) && s.AnzahlGewaehlt() > 1 && s.beginneMehrere(id) {
			return // Ziehen an einem gewählten verschiebt alle gewählten (Punkt 3)
		}
		if mit := s.gruppenMitglieder(id); len(mit) > 1 { // ein Mitglied wählt die ganze Gruppe (ADR-0044 Punkt 3)
			s.setzeAuswahl(id, mit)
			if s.beginneMehrere(id) {
				return
			}
		}
		s.waehleNur(id)
		obj, _ := s.D.Objekt(id)
		s.lupenTeil = LupeGanz
		if l, ist := obj.(document.Lupe); ist {
			s.lupenTeil, _ = lupenTeil(l, q, s.toleranz())
		}
		if s.D.BeginneZug(id) == nil {
			s.zug, s.startObj = zugObjekt, obj
		}
		return
	}
	if s.imBild(p) { // Ziehen auf freier Fläche im Bild zieht einen Rahmen (ADR-0039 Punkt 2)
		s.beginneRahmen(p)
		return
	}
	if !s.Umschalt {
		s.waehleNur(0)
	}
	s.zug = zugAnsicht
}

// Ziehen führt den Zug zum Fensterpunkt p.
func (s *Sitzung) Ziehen(p document.Punkt) {
	if s.pan {
		if s.bewegt || p.Minus(s.start).Laenge() >= Ziehschwelle {
			s.bewegt, s.eingepasst = true, false
			s.Abb = s.startAbb.Verschoben(p.Minus(s.start))
		}
		return
	}
	if s.textBereichZiehen(p) {
		return
	}
	if s.zug == zugText && s.textZieht && !s.gesperrt() {
		s.zieheTextfeld(p)
		return
	}
	if s.zug == keinZug || s.zug == zugText || s.gesperrt() {
		return
	}
	if !s.bewegt && p.Minus(s.start).Laenge() < Ziehschwelle {
		return
	}
	s.bewegt, s.zugOrt = true, p
	switch s.zug {
	case zugAnsicht:
		s.eingepasst = false
		s.Abb = s.startAbb.Verschoben(p.Minus(s.start))
	case zugObjekt:
		d := s.original(p).Minus(s.original(s.start))
		if l, ok := s.startObj.(document.Lupe); ok && s.lupenTeil != LupeGanz {
			s.zieheLupenTeil(l, d)
			break
		}
		d, linien := s.rasteRechteck(s.startObj.Grenzen(), d, s.startObj.Kennung())
		e := s.begrenzeVerschieben(s.startObj, d)
		s.linien = nurWennGleich(linien, d, e)
		_ = s.D.ZugSetze(Verschiebe(s.startObj, e))
	case zugGriff:
		q, linien := s.original(p), []Hilfslinie(nil)
		// Die Größe eines gedrehten Objekts rastet nicht ein (ADR-0062 Punkt 5): Kanten und Mitten anderer Objekte
		// liegen achsparallel, die gezogene Kante nicht. Die Spitze ist ein Punkt und rastet weiter.
		if document.WinkelVon(s.startObj) == 0 || s.griff == GriffSpitze {
			q, linien = s.rastePunkt(q, s.startObj.Kennung())
		}
		if s.griff == GriffSpitze { // die Spitze bleibt im sichtbaren Bild, sonst wäre sie nicht mehr zu greifen
			q = s.D.ZuOriginal(s.klemmeAnsicht(s.D.ZuAnsicht(q)))
		}
		o := s.begrenzeGriff(s.startObj, s.griff, q)
		s.linien = linienAmGriff(s.D, linien, o, s.griff)
		_ = s.D.ZugSetze(o)
	case zugNeu:
		s.zieheNeu(p)
	case zugZuschnitt:
		s.zieheZuschnitt(p)
	case zugRahmen:
		s.mf.rahmenB = p
	case zugMehrere:
		s.zieheMehrere(p)
	case zugDrehen:
		s.zieheDrehung(p)
	case zugBereich:
		s.zieheBereich(p)
	}
}

// Loslassen beendet den Zug; ein Objektzug landet als eine Änderung im Verlauf (ohne Bewegung als keine), ein neues
// Objekt als eine Änderung, wenn es groß genug ist. Eine Texteingabe läuft weiter.
func (s *Sitzung) Loslassen(p document.Punkt) {
	if s.pan {
		s.Ziehen(p)
		s.pan = false
		return
	}
	if s.textBereichLoslassen(p) {
		return
	}
	if s.textZieht && s.zug == zugText && !s.gesperrt() {
		s.zieheTextfeld(p)
	}
	s.textZieht = false
	if s.zug == zugText || s.gesperrt() {
		return
	}
	s.Ziehen(p)
	vor := s.D.Stand()
	switch s.zug {
	case zugObjekt, zugGriff, zugDrehen:
		if s.bewegt {
			_ = s.D.BeendeZug() // ein unveränderter Zug hinterlässt keinen neuen Stand
		} else {
			_ = s.D.BrecheZugAb()
		}
	case zugNeu:
		s.beendeNeu()
	case zugZuschnitt:
		s.zuschneideRahmen()
	case zugRahmen:
		s.beendeRahmen()
	case zugMehrere:
		s.loslassenMehrere()
	case zugBereich:
		s.bereichLoslassen()
	}
	s.merkeAenderung(vor)
	if s.zug != zugText { // eine aufgezogene Sprechblase geht in die Texteingabe über (beendeBlase)
		s.zug = keinZug
	}
}

// merkeAenderung hebt die Verwerfen-Marke auf, wenn sich der Stand seit vor geändert hat: Jede neue Bearbeitung nach
// einem gescheiterten Speichern verlangt einen neuen Speicherversuch, auch wenn Rückgängig danach denselben Stand
// wieder herstellt (F-154).
func (s *Sitzung) merkeAenderung(vor uint64) {
	if s.D.Stand() != vor {
		s.verwerfen = false
	}
}

// imBild meldet, ob der Fensterpunkt p im gezeigten Bild liegt (Bildflaeche: Ansicht nach Zuschnitt und Stauchen,
// beim Zuschneiden die Vollansicht; Rand eingeschlossen).
func (s *Sitzung) imBild(p document.Punkt) bool {
	a, f := s.Abb.ZuAnsicht(p), s.Bildflaeche()
	return a.X >= float64(f.Min.X) && a.Y >= float64(f.Min.Y) && a.X <= float64(f.Max.X) && a.Y <= float64(f.Max.Y)
}

// klemmeAnsicht begrenzt einen Ansichtspunkt auf das gezeigte Bild (Bildflaeche).
func (s *Sitzung) klemmeAnsicht(a document.Punkt) document.Punkt {
	f := s.Bildflaeche()
	return document.Pt(math.Max(float64(f.Min.X), math.Min(float64(f.Max.X), a.X)),
		math.Max(float64(f.Min.Y), math.Min(float64(f.Max.Y), a.Y)))
}

// Abbrechen stellt den Stand vor dem Zug wieder her (Esc während des Ziehens, Zeiger-Cancel). Eine Texteingabe bleibt
// (sie verwirft nur TextAbbrechen).
func (s *Sitzung) Abbrechen() {
	s.textZieht = false // Esc oder Zeiger-Cancel beendet auch das Aufziehen eines Textfelds; der Text bleibt
	if s.textBereichAbbrechen() {
		return
	}
	if s.farbZug { // Ziehen im Farbwähler: Objekt wie vorher (Sitzungs-QA A-1)
		s.BrecheFarbZugAb()
		return
	}
	if s.breiteZug {
		s.BrecheBreiteZugAb()
		return
	}
	if s.pan {
		s.Abb, s.pan = s.startAbb, false
		return
	}
	switch s.zug {
	case zugText:
		return
	case zugObjekt, zugGriff, zugMehrere, zugDrehen:
		_ = s.D.BrecheZugAb()
	case zugNeu:
		if s.neuID != 0 {
			_ = s.D.BrecheZugAb()
		}
		s.rahmen = false
		s.vl.druck = false // die Ecke des Drucks fällt weg, die Form im Aufbau bleibt (ADR-0065)
	case zugZuschnitt:
		s.rahmen = false
	case zugAnsicht:
		s.Abb = s.startAbb
	case zugRahmen:
		s.brecheRahmenAb()
	case zugBereich:
		s.bereichAbbrechen()
	}
	s.zug = keinZug
}

// Zieht meldet einen laufenden Zug mit der Maus (nicht die Texteingabe, dafür TextLaeuft).
func (s *Sitzung) Zieht() bool {
	return s.pan || s.farbZug || s.breiteZug || s.tb.zieht || (s.zug != keinZug && s.zug != zugText)
}

// Rueckgaengig nimmt die letzte Änderung zurück (nicht während eines Zugs, F-18). Verschwindet dabei das
// ausgewählte Objekt, endet die Auswahl.
func (s *Sitzung) Rueckgaengig() bool {
	if s.zug == keinZug && !s.gesperrt() && s.RahmenVerwerfen() {
		return true // ein offener Rahmen ist noch kein Schritt: Rückgängig nimmt nur ihn weg (ADR-0023 Nachtrag 23)
	}
	if s.zug == keinZug && !s.gesperrt() && s.VieleckLaeuft() { // die Form im Aufbau ist kein Schritt: die letzte Ecke weg (ADR-0065)
		if !s.VieleckZurueck() {
			s.VieleckVerwerfen()
		}
		return true
	}
	return s.verlauf(s.D.Rueckgaengig)
}

// Wiederholen stellt die zuletzt zurückgenommene Änderung wieder her.
func (s *Sitzung) Wiederholen() bool {
	if s.zug == keinZug && s.VieleckLaeuft() {
		// Wiederholen änderte die Ansicht unter der Form im Aufbau, die Rückgängig zuerst bedient (ADR-0065 Nachtrag 2,
		// F-1467): erst schließen oder verwerfen.
		return false
	}
	return s.verlauf(s.D.Wiederholen)
}

func (s *Sitzung) verlauf(f func() error) bool {
	if s.zug != keinZug || s.gesperrt() {
		return false
	}
	z, g, st, lw := s.D.Zuschnitt(), s.D.Groesse(), s.D.Streifen(), s.D.Leinwand()
	verborgen := s.vorAnsicht()
	if f() != nil {
		return false
	}
	if s.D.Leinwand() != lw {
		s.bildAenderung++ // Farbe des Rands zurückgenommen bzw. wiederholt (ADR-0059)
	}
	s.bereinigeAuswahl()  // ADR-0039 Punkt 1: Verschwundenes fällt heraus, das oberste übrige rückt nach
	s.mf.geschaltet = nil // Rückgängig/Wiederholen verwerfen das Gedächtnis von Strg+H/L ausdrücklich (F-971)
	if s.D.Zuschnitt() != z || s.D.Groesse() != g || !slices.Equal(s.D.Streifen(), st) {
		// Zuschnitt oder Streifen zurückgenommen bzw. wiederholt: neu einpassen (ADR-0023 Punkt 5), wie nach dem
		// Zuschneiden melden, wenn mehr verborgen ist (F-184).
		s.ansichtGeaendert(verborgen)
	}
	return true
}

// Loeschen entfernt das ausgewählte Objekt.
func (s *Sitzung) Loeschen() bool {
	if s.zug != keinZug || s.Auswahl == 0 || s.gesperrt() {
		return false
	}
	if s.AnzahlGewaehlt() > 1 {
		return s.loescheMehrere() // alle gewählten in einem Schritt (ADR-0039 Punkt 3)
	}
	vor := s.D.Stand()
	if s.D.Entfernen(s.Auswahl) != nil {
		return false
	}
	s.merkeAenderung(vor)
	s.waehleNur(0)
	return true
}

// Abwaehlen hebt die Auswahl auf (Esc ohne Zug).
func (s *Sitzung) Abwaehlen() { s.waehleNur(0) }

// Gespeichert meldet, dass der aktuelle Stand gespeichert ist. Hält der Verlauf eine Schwärzung, wird er geleert:
// Nach dem Speichern holt kein Rückgängig ungeschwärzte Pixel zurück, die ein weiteres Speichern auf die Platte
// brächte (ADR-0022 Punkt 3).
func (s *Sitzung) Gespeichert() {
	s.gespeichert, s.verwerfen = s.D.Stand(), false
	s.D.SchwaerzungenGesichert() // Liste der Rettungskopie wieder vollständig (ADR-0029, V7-3)
	if s.D.VerlaufMitSchwaerzung() {
		_ = s.D.VergissVerlauf() // während eines Zugs nicht möglich; gespeichert wird ohne Zug
	}
}

// Ungesichert meldet, ob beim Schließen noch gespeichert werden muss: geändert und nicht schon nach einem gescheiterten
// Speichern zum Verwerfen freigegeben (SchliessenAnfrage, SpeichernEnde).
func (s *Sitzung) Ungesichert() bool {
	return s.Geaendert() && !(s.verwerfen && s.verwerfenBei == s.D.Stand())
}

// Schluss ist der Ausgang einer Schließen-Anfrage.
type Schluss int

const (
	// SchlussZu: Das Fenster darf schließen (nichts zu speichern, gespeichert oder Verwerfen bestätigt).
	SchlussZu Schluss = iota
	// SchlussFehler: Speichern ist gescheitert, das Fenster bleibt offen und zeigt den Fehler. Eine weitere Anfrage
	// ohne neue Änderung schließt und verwirft den Stand.
	SchlussFehler
	// SchlussHinweis: gespeichert, aber mit einer Warnung (z. B. auf eine neue Aufnahme ausgewichen); das Fenster bleibt
	// offen, damit sie gelesen wird. Die nächste Anfrage schließt.
	SchlussHinweis
)
