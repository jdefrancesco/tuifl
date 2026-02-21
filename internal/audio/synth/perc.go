package synth

import (
	"math"
	"math/rand"

	"github.com/jdefrancesco/tuifl/internal/audio/dsp"
)

type Perc struct {
	vol float64
	env dsp.Env
	ph  float64
	sr  float64
	rng *rand.Rand
}

func NewPerc(sampleRate int, vol float64) *Perc {
	return NewPercWithRand(sampleRate, vol, nil)
}

func NewPercWithRand(sampleRate int, vol float64, rng *rand.Rand) *Perc {
	return &Perc{
		vol: vol,
		env: dsp.NewEnv(sampleRate, 0.10),
		sr:  float64(sampleRate),
		rng: rng,
	}
}

func (p *Perc) Next() (l, r float64, alive bool) {
	amp, ok := p.env.Next()
	if !ok {
		return 0, 0, false
	}
	p.ph += 2 * math.Pi * 520.0 / p.sr
	tone := math.Sin(p.ph) * 0.5
	noiseSrc := rand.Float64
	if p.rng != nil {
		noiseSrc = p.rng.Float64
	}
	noise := (noiseSrc()*2 - 1) * 0.2
	out := (tone + noise) * amp * p.vol * 0.35
	return out, out, true
}
