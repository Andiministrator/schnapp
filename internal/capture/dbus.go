// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"fmt"
	"io"
	"os"
	"syscall"

	"github.com/godbus/dbus/v5"
)

// dbusTransport ist die echte Umsetzung von transport auf dem Session-Bus. Die Verbindung wird einmal gehalten
// und mit Close geschlossen.
type dbusTransport struct {
	conn *dbus.Conn
	// rufe ist die Naht für Tests (F-56): ruft die Methode auf und liefert den Antwortkörper. nil = echter Bus.
	rufe func(ctx context.Context, s schnittstelle, methode string, aufruf []any) ([]any, error)
}

// pipeGrenze begrenzt die Pipe-Daten; Paketvariable, damit der Test die Grenze ohne 1 GiB prüfen kann.
var pipeGrenze int64 = MaxBytes

func (t *dbusTransport) aufruf(ctx context.Context, s schnittstelle, methode string, aufruf []any) ([]any, error) {
	if t.rufe != nil {
		return t.rufe(ctx, s, methode, aufruf)
	}
	c := t.conn.Object(kwinDienst, s.pfad).CallWithContext(ctx, s.name+"."+methode, 0, aufruf...)
	return c.Body, c.Err
}

func neuerDBusTransport(ctx context.Context) (*dbusTransport, error) {
	c, err := verbindeBus(ctx)
	if err != nil {
		return nil, err
	}
	return &dbusTransport{conn: c}, nil
}

// verbindeBus öffnet eine eigene Verbindung zum Session-Bus (nicht SessionBus(), deshalb schließbar). Auch der
// Verbindungsaufbau (Auth, Hello) steht unter ctx (Kritik Abschluss S18 K-4, F-1662).
func verbindeBus(ctx context.Context) (*dbus.Conn, error) {
	return dbus.ConnectSessionBus(dbus.WithContext(ctx))
}

func (t *dbusTransport) Close() error { return t.conn.Close() }

func (t *dbusTransport) version(ctx context.Context, s schnittstelle) (uint32, error) {
	var v dbus.Variant
	err := t.conn.Object(kwinDienst, s.pfad).
		CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, s.name, "Version").Store(&v)
	if err != nil {
		return 0, err
	}
	n, ok := v.Value().(uint32)
	if !ok {
		return 0, fmt.Errorf("Version hat Typ %T", v.Value())
	}
	return n, nil
}

// fensterInfo fragt KWin nach den Angaben eines Fensters (Methode getWindowInfo der Schnittstelle org.kde.KWin).
func (t *dbusTransport) fensterInfo(ctx context.Context, uuid string) (map[string]dbus.Variant, error) {
	var info map[string]dbus.Variant
	err := t.conn.Object(kwinDienst, "/KWin").CallWithContext(ctx, "org.kde.KWin.getWindowInfo", 0, uuid).Store(&info)
	return info, err
}

func (t *dbusTransport) capture(ctx context.Context, s schnittstelle, methode string, args []any, opt map[string]dbus.Variant) (map[string]dbus.Variant, datenquelle, error) {
	aufruf := append(append([]any{}, args...), opt)
	var antwort map[string]dbus.Variant
	if s.memfd {
		fd := dbus.UnixFD(-1)
		body, err := t.aufruf(ctx, s, methode, aufruf)
		if err == nil {
			err = dbus.Store(body, &fd, &antwort)
		}
		if err != nil {
			if fd >= 0 { // FD kam an, die übrige Antwort nicht: nicht offen liegen lassen (F-56)
				syscall.Close(int(fd))
			}
			return nil, nil, err
		}
		if fd < 0 {
			return nil, nil, fmt.Errorf("ungültiger Dateideskriptor %d", fd)
		}
		return antwort, &memfdQuelle{f: os.NewFile(uintptr(fd), "memfd")}, nil
	}
	r, w, err := os.Pipe()
	if err != nil {
		return nil, nil, err
	}
	p := &pipeQuelle{r: r, fertig: make(chan gelesen, 1)}
	go func() { // KWin schreibt erst nach der Antwort; parallel lesen, sonst blockiert die Pipe
		d, err := liesBegrenzt(r, pipeGrenze)
		p.fertig <- gelesen{d, err}
	}()
	aufruf = append(aufruf, dbus.UnixFD(w.Fd()))
	body, err := t.aufruf(ctx, s, methode, aufruf)
	if err == nil {
		err = dbus.Store(body, &antwort)
	}
	w.Close() // unsere Kopie schließen, damit das Lesen mit KWins Ende EOF bekommt
	if err != nil {
		p.Close()
		return nil, nil, err
	}
	p.ctx = ctx
	return antwort, p, nil
}

type gelesen struct {
	daten []byte
	err   error
}

// pipeQuelle sammelt die Pipe-Daten von ScreenShot2.
type pipeQuelle struct {
	r      *os.File
	fertig chan gelesen
	ctx    context.Context
}

func (p *pipeQuelle) lies(n uint64) ([]byte, error) {
	select {
	case g := <-p.fertig:
		if g.err != nil {
			return nil, g.err
		}
		if uint64(len(g.daten)) < n {
			return nil, fmt.Errorf("Pipe lieferte %d Bytes, nötig %d", len(g.daten), n)
		}
		return g.daten[:n], nil
	case <-p.ctx.Done():
		return nil, p.ctx.Err()
	}
}

func (p *pipeQuelle) Close() error { return p.r.Close() } // weckt auch einen noch lesenden Goroutine-Aufruf

// memfdQuelle liest den memfd von ScreenShot3 (ReadAt, ohne mmap: ein Kopiervorgang, keine Signalgefahr bei einer
// nachträglich verkleinerten Datei).
type memfdQuelle struct{ f *os.File }

func (m *memfdQuelle) lies(n uint64) ([]byte, error) {
	st, err := m.f.Stat()
	if err != nil {
		return nil, err
	}
	if st.Size() < 0 || uint64(st.Size()) < n {
		return nil, fmt.Errorf("memfd hat %d Bytes, nötig %d", st.Size(), n)
	}
	buf := make([]byte, n) // n ≤ MaxBytes, geprüft in groesseRoh
	if _, err := io.ReadFull(io.NewSectionReader(m.f, 0, int64(n)), buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func (m *memfdQuelle) Close() error { return m.f.Close() }
