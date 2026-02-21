package synth

import (
	"math/rand"

	"github.com/jdefrancesco/tuifl/internal/audio/dsp"
)

type Hat struct {
	vol float64
	env dsp.Env
	z1  float64
	rng *rand.Rand
}

func NewHat(sampleRate int, vol float64) *Hat {
	return NewHatWithRand(sampleRate, vol, nil)
}

func NewHatWithRand(sampleRate int, vol float64, rng *rand.Rand) *Hat {
	return &Hat{
		vol: vol,
		env: dsp.NewEnv(sampleRate, 0.08),
		rng: rng,
	}
}

func (h *Hat) Next() (l, r float64, alive bool) {
	amp, ok := h.env.Next()
	if !ok {
		return 0, 0, false
	}
	noiseSrc := rand.Float64
	if h.rng != nil {
		noiseSrc = h.rng.Float64
	}
	x := (noiseSrc()*2 - 1)
	y := x - h.z1
	h.z1 = x
	out := y * amp * h.vol * 0.7
	return out, out, true
}
