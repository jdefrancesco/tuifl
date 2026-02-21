package app

import "github.com/jdefrancesco/tuifl/internal/audio/engine"

// PresetBasic returns a modified copy of the provided pattern shape.
func PresetBasic(p engine.Pattern) engine.Pattern {
	// clear
	for t := range p.Tracks {
		for s := 0; s < p.Steps; s++ {
			p.Tracks[t].Steps[s] = false
			p.Tracks[t].Vels[s] = 0
		}
	}

	set := func(t, s int, v float64) {
		if t < 0 || t >= len(p.Tracks) || s < 0 || s >= p.Steps {
			return
		}
		p.Tracks[t].Steps[s] = true
		p.Tracks[t].Vels[s] = clamp(v, 0, 1)
	}

	// kick
	for _, s := range []int{0, 8} {
		set(0, s, 1.0)
	}
	for _, s := range []int{4, 12} {
		set(0, s, 0.7)
	}

	// snare
	for _, s := range []int{4, 12} {
		set(1, s, 1.0)
	}

	// hats
	for s := 0; s < p.Steps; s += 2 {
		v := 0.5
		if (s/2)%2 == 0 {
			v = 0.8
		}
		set(2, s, v)
	}

	// bass groove
	for _, s := range []int{0, 3, 7, 8, 11, 15} {
		set(3, s, 0.7)
	}

	// lead stabs
	for _, s := range []int{2, 6, 10, 14} {
		set(4, s, 0.6)
	}

	return p
}

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
