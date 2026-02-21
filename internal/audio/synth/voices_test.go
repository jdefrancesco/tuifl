package synth

import (
	"math"
	"math/rand"
	"testing"
)

func TestKickVoiceEndsAndIsFinite(t *testing.T) {
	//TODO: Replace rand.Seed with new 1.20 rand method.
	rand.Seed(1)
	v := NewKick(1000, 0.5)

	count := 0
	for {
		l, r, alive := v.Next()
		if !alive {
			break
		}
		if math.IsNaN(l) || math.IsNaN(r) || math.IsInf(l, 0) || math.IsInf(r, 0) {
			t.Fatalf("invalid sample l=%v r=%v", l, r)
		}
		count++
		if count > 2000 { // should finish well before this at sr=1000
			t.Fatalf("kick ran too long")
		}
	}
	if count == 0 {
		t.Fatalf("expected some samples")
	}

	// Once ended, should stay ended.
	_, _, alive := v.Next()
	if alive {
		t.Fatalf("expected kick to remain ended")
	}
}

func TestSnareAndHatEnd(t *testing.T) {
	rand.Seed(1)
	voices := []Voice{NewSnare(1000, 0.5), NewHat(1000, 0.5)}

	for i, v := range voices {
		count := 0
		for {
			l, r, alive := v.Next()
			if !alive {
				break
			}
			if math.IsNaN(l) || math.IsNaN(r) || math.IsInf(l, 0) || math.IsInf(r, 0) {
				t.Fatalf("voice %d invalid sample l=%v r=%v", i, l, r)
			}
			count++
			if count > 2000 {
				t.Fatalf("voice %d ran too long", i)
			}
		}
		if count == 0 {
			t.Fatalf("voice %d produced no samples", i)
		}
	}
}
