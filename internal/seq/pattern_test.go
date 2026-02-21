package seq

import (
	"testing"

	"github.com/jdefrancesco/tuifl/internal/audio/engine"
)

func TestToggleStepSetsAndClearsVelocity(t *testing.T) {
	p := engine.DefaultPattern(1, 4)

	ToggleStep(&p, 0, 2, 0.8)
	if !p.Tracks[0].Steps[2] {
		t.Fatalf("expected step to be on")
	}
	if p.Tracks[0].Vels[2] != 0.8 {
		t.Fatalf("expected vel 0.8, got %v", p.Tracks[0].Vels[2])
	}

	ToggleStep(&p, 0, 2, 0.8)
	if p.Tracks[0].Steps[2] {
		t.Fatalf("expected step to be off")
	}
	if p.Tracks[0].Vels[2] != 0 {
		t.Fatalf("expected vel 0 after toggle off, got %v", p.Tracks[0].Vels[2])
	}
}

func TestSetStepVelocityClampsAndEnables(t *testing.T) {
	p := engine.DefaultPattern(1, 4)

	SetStepVelocity(&p, 0, 1, 2.0)
	if !p.Tracks[0].Steps[1] {
		t.Fatalf("expected step to be on")
	}
	if p.Tracks[0].Vels[1] != 1.0 {
		t.Fatalf("expected vel clamped to 1.0, got %v", p.Tracks[0].Vels[1])
	}

	SetStepVelocity(&p, 0, 1, -1.0)
	if p.Tracks[0].Vels[1] != 0.0 {
		t.Fatalf("expected vel clamped to 0.0, got %v", p.Tracks[0].Vels[1])
	}
}

func TestClearTrackAndClearAll(t *testing.T) {
	p := engine.DefaultPattern(2, 4)
	SetStepVelocity(&p, 0, 0, 0.5)
	SetStepVelocity(&p, 1, 3, 0.7)

	ClearTrack(&p, 0)
	for i := 0; i < p.Steps; i++ {
		if p.Tracks[0].Steps[i] || p.Tracks[0].Vels[i] != 0 {
			t.Fatalf("expected track 0 cleared")
		}
	}
	if !p.Tracks[1].Steps[3] {
		t.Fatalf("expected track 1 untouched")
	}

	ClearAll(&p)
	for tr := range p.Tracks {
		for i := 0; i < p.Steps; i++ {
			if p.Tracks[tr].Steps[i] || p.Tracks[tr].Vels[i] != 0 {
				t.Fatalf("expected track %d cleared", tr)
			}
		}
	}
}

func TestAdjustTrackVolClamps(t *testing.T) {
	p := engine.DefaultPattern(1, 4)
	p.Tracks[0].Vol = 0.9

	AdjustTrackVol(&p, 0, 0.5)
	if p.Tracks[0].Vol != 1.0 {
		t.Fatalf("expected vol clamped to 1.0, got %v", p.Tracks[0].Vol)
	}

	AdjustTrackVol(&p, 0, -2.0)
	if p.Tracks[0].Vol != 0.0 {
		t.Fatalf("expected vol clamped to 0.0, got %v", p.Tracks[0].Vol)
	}
}
