package synth

import (
	"math"

	"github.com/jdefrancesco/tuifl/internal/audio/dsp"
)

type Kick struct {
	sr  float64
	vol float64
	env dsp.Env

	ph  float64
	f0  float64
	f1  float64
	t   int
	len int
}

func NewKick(sampleRate int, vol float64) *Kick {
	seconds := 0.22
	return &Kick{
		sr:  float64(sampleRate),
		vol: vol,
		env: dsp.NewEnv(sampleRate, seconds),
		f0:  120.0,
		f1:  45.0,
		len: int(seconds * float64(sampleRate)),
	}
}

func (k *Kick) Next() (l, r float64, alive bool) {
	amp, ok := k.env.Next()
	if !ok {
		return 0, 0, false
	}
	x := float64(k.t) / float64(max(1, k.len))
	f := k.f1 + (k.f0-k.f1)*math.Exp(-10.0*x)

	k.ph += 2 * math.Pi * f / k.sr
	s := math.Sin(k.ph) * amp * k.vol * 1.2

	k.t++
	return s, s, true
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
