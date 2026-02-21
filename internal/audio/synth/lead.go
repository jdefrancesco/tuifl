package synth

import (
	"math"

	"github.com/jdefrancesco/tuifl/internal/audio/dsp"
)

type Lead struct {
	sr   float64
	vol  float64
	env  dsp.Env
	ph   float64
	freq float64
}

func NewLead(sampleRate int, vol float64, note int) *Lead {
	f := 440.0 * math.Pow(2, (float64(note)-69)/12.0)
	return &Lead{
		sr:   float64(sampleRate),
		vol:  vol,
		env:  dsp.NewEnv(sampleRate, 0.22),
		freq: f,
	}
}

func (l1 *Lead) Next() (l, r float64, alive bool) {
	amp, ok := l1.env.Next()
	if !ok {
		return 0, 0, false
	}
	l1.ph += l1.freq / l1.sr
	if l1.ph >= 1.0 {
		l1.ph -= 1.0
	}
	s := 2*l1.ph - 1
	out := s * amp * l1.vol * 0.25
	return out, out, true
}
