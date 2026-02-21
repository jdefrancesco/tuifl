package dsp

import "math"

type Env struct {
	t int
	n int
}

func NewEnv(sampleRate int, seconds float64) Env {
	n := int(seconds * float64(sampleRate))
	if n < 1 {
		n = 1
	}
	return Env{t: 0, n: n}
}

func (e *Env) Next() (amp float64, alive bool) {
	if e.t >= e.n {
		return 0, false
	}
	x := float64(e.t) / float64(e.n)
	amp = math.Exp(-6.0 * x)
	e.t++
	return amp, true
}
