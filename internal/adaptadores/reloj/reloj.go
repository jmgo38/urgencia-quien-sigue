package reloj

import "time"

// Sistema reloj real (producción).
type Sistema struct{}

func (Sistema) Now() time.Time { return time.Now().UTC() }

// Fake reloj fijo o avanzable para tests.
type Fake struct {
	T time.Time
}

func (f *Fake) Now() time.Time { return f.T }

func (f *Fake) Advance(d time.Duration) { f.T = f.T.Add(d) }

func (f *Fake) Set(t time.Time) { f.T = t }
