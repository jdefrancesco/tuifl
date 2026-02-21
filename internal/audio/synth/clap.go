package synth

import (
	"math"
	"math/rand"
)

type Clap struct {
	vol float64
	t   int
	n   int
	rng *rand.Rand
}

func NewClap(sampleRate int, vol float64) *Clap {
	return NewClapWithRand(sampleRate, vol, nil)
}

func NewClapWithRand(sampleRate int, vol float64, rng *rand.Rand) *Clap {
	return &Clap{
		vol: vol,
		t:   0,
		n:   int(0.14 * float64(sampleRate)),
		rng: rng,
	}
}

func (c *Clap) Next() (l, r float64, alive bool) {
	if c.t >= c.n {
		return 0, 0, false
	}
	x := float64(c.t) / float64(max(1, c.n))

	b1 := math.Exp(-120 * math.Abs(x-0.10))
	b2 := math.Exp(-120 * math.Abs(x-0.18))
	b3 := math.Exp(-120 * math.Abs(x-0.26))
	b := (b1 + b2 + b3) * 0.9

	noiseSrc := rand.Float64
	if c.rng != nil {
		noiseSrc = c.rng.Float64
	}
	noise := (noiseSrc()*2 - 1)
	out := noise * b * c.vol * 0.35

	c.t++
	return out, out, true
}
