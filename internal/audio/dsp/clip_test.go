package dsp

import (
	"math"
	"testing"
)

func TestSoftClipIsOddAndBounded(t *testing.T) {
	vals := []float64{0, 0.1, 1, 5, 50}
	for _, x := range vals {
		y := SoftClip(x)
		yn := SoftClip(-x)
		if math.IsNaN(y) || math.IsInf(y, 0) {
			t.Fatalf("SoftClip(%v) produced invalid value %v", x, y)
		}
		if y < -1 || y > 1 {
			t.Fatalf("SoftClip(%v)=%v not in [-1,1]", x, y)
		}
		if math.Abs(y+yn) > 1e-12 {
			t.Fatalf("expected odd symmetry: SoftClip(%v)+SoftClip(%v) = 0, got %v", x, -x, y+yn)
		}
	}
}
