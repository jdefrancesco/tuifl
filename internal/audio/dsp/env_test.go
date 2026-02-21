package dsp

import (
	"math"
	"testing"
)

func TestEnvNextDecaysAndStops(t *testing.T) {
	sr := 1000
	seconds := 0.01
	e := NewEnv(sr, seconds)

	prev := math.Inf(1)
	count := 0
	for {
		amp, alive := e.Next()
		if !alive {
			break
		}
		if amp <= 0 {
			t.Fatalf("expected amp > 0, got %v", amp)
		}
		if amp > prev {
			t.Fatalf("expected non-increasing amp, got %v after %v", amp, prev)
		}
		prev = amp
		count++
		if count > sr { // sanity guard
			t.Fatalf("env ran too long")
		}
	}

	if count == 0 {
		t.Fatalf("expected at least 1 sample")
	}

	// Once dead, it should stay dead.
	amp, alive := e.Next()
	if alive || amp != 0 {
		t.Fatalf("expected dead env to return (0,false), got (%v,%v)", amp, alive)
	}
}
