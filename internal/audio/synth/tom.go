package synth

import (
	"math"

	"github.com/jdefrancesco/tuifl/internal/audio/dsp"
)

type Tom struct {
	sr   float64
	vol  float64
	env  dsp.Env
	ph   float64
	freq float64
}

func NewTom(sampleRate int, vol float64, note int) *Tom {
	f := 110.0 * math.Pow(2, (float64(note%12))/12.0)
	return &Tom{
		sr:   float64(sampleRate),
		vol:  vol,
		env:  dsp.NewEnv(sampleRate, 0.22),
		freq: f,
	}
}

func (t1 *Tom) Next() (l, r float64, alive bool) {
	amp, ok := t1.env.Next()
	if !ok {
		return 0, 0, false
	}
	t1.ph += 2 * math.Pi * t1.freq / t1.sr
	s := math.Sin(t1.ph) * amp * t1.vol * 0.6
	return s, s, true
}
