package synth

import (
	"math"

	"github.com/jdefrancesco/tuifl/internal/audio/dsp"
)

type Bass struct {
	sr   float64
	vol  float64
	env  dsp.Env
	ph   float64
	freq float64
}

func NewBass(sampleRate int, vol float64, note int) *Bass {
	f := 440.0 * math.Pow(2, (float64(note)-69)/12.0)
	return &Bass{
		sr:   float64(sampleRate),
		vol:  vol,
		env:  dsp.NewEnv(sampleRate, 0.28),
		freq: f,
	}
}

func (b *Bass) Next() (l, r float64, alive bool) {
	amp, ok := b.env.Next()
	if !ok {
		return 0, 0, false
	}
	b.ph += 2 * math.Pi * b.freq / b.sr
	s := 1.0
	if math.Sin(b.ph) < 0 {
		s = -1.0
	}
	out := s * amp * b.vol * 0.35
	return out, out, true
}
