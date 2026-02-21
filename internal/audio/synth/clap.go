package synth

import (
	"math"
	"math/rand"
)

type Clap struct {
	vol float64
	t   int
	n   int
}

func NewClap(sampleRate int, vol float64) *Clap {
	return &Clap{
		vol: vol,
		t:   0,
		n:   int(0.14 * float64(sampleRate)),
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

	noise := (rand.Float64()*2 - 1)
	out := noise * b * c.vol * 0.35

	c.t++
	return out, out, true
}
