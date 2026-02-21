package dsp

import "math"

func SoftClip(x float64) float64 {
	return math.Tanh(x * 1.2)
}
