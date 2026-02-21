package synth

import (
	"math"
	"math/rand"

	"github.com/jdefrancesco/tuifl/internal/audio/dsp"
)

type Snare struct {
	sr  float64
	vol float64
	env dsp.Env
	ph  float64
	rng *rand.Rand
}

func NewSnare(sampleRate int, vol float64) *Snare {
	return NewSnareWithRand(sampleRate, vol, nil)
}

func NewSnareWithRand(sampleRate int, vol float64, rng *rand.Rand) *Snare {
	return &Snare{
		sr:  float64(sampleRate),
		vol: vol,
		env: dsp.NewEnv(sampleRate, 0.18),
		rng: rng,
	}
}

func (s *Snare) Next() (l, r float64, alive bool) {
	amp, ok := s.env.Next()
	if !ok {
		return 0, 0, false
	}
	noiseSrc := rand.Float64
	if s.rng != nil {
		noiseSrc = s.rng.Float64
	}
	noise := (noiseSrc()*2 - 1) * 0.9
	s.ph += 2 * math.Pi * 190.0 / s.sr
	tone := math.Sin(s.ph) * 0.3

	out := (noise + tone) * amp * s.vol
	return out, out, true
}
