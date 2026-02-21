package engine

import "testing"

func TestDeepCopyPatternIsIndependent(t *testing.T) {
	p := DefaultPattern(2, 4)
	p.Tracks[0].Steps[1] = true
	p.Tracks[0].Vels[1] = 0.5
	p.Tracks[1].Name = "X"

	cp := deepCopyPattern(p)

	// Mutate original; copy should not change.
	p.Tracks[0].Steps[1] = false
	p.Tracks[0].Vels[1] = 0
	p.Tracks[1].Name = "Y"

	if cp.Tracks[0].Steps[1] != true || cp.Tracks[0].Vels[1] != 0.5 {
		t.Fatalf("expected copy to preserve step/vel")
	}
	if cp.Tracks[1].Name != "X" {
		t.Fatalf("expected copy to preserve name")
	}

	// Ensure slices are not aliased.
	if &cp.Tracks[0].Steps[0] == &p.Tracks[0].Steps[0] {
		t.Fatalf("steps slice aliased")
	}
	if len(cp.Tracks[0].Vels) > 0 && len(p.Tracks[0].Vels) > 0 {
		if &cp.Tracks[0].Vels[0] == &p.Tracks[0].Vels[0] {
			t.Fatalf("vels slice aliased")
		}
	}
}
