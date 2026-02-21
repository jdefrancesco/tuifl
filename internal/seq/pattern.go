package seq

import "github.com/jdefrancesco/tuifl/internal/audio/engine"

func ToggleStep(p *engine.Pattern, track, step int, defaultVel float64) {
	if !valid(p, track, step) {
		return
	}
	tr := &p.Tracks[track]
	tr.Steps[step] = !tr.Steps[step]
	if tr.Steps[step] {
		if tr.Vels[step] <= 0 {
			tr.Vels[step] = clamp(defaultVel, 0, 1)
		}
	} else {
		tr.Vels[step] = 0
	}
}

func SetStepVelocity(p *engine.Pattern, track, step int, vel float64) {
	if !valid(p, track, step) {
		return
	}
	tr := &p.Tracks[track]
	tr.Steps[step] = true
	tr.Vels[step] = clamp(vel, 0, 1)
}

func ClearTrack(p *engine.Pattern, track int) {
	if p == nil || track < 0 || track >= len(p.Tracks) {
		return
	}
	tr := &p.Tracks[track]
	for s := 0; s < p.Steps; s++ {
		tr.Steps[s] = false
		tr.Vels[s] = 0
	}
}

func ClearAll(p *engine.Pattern) {
	if p == nil {
		return
	}
	for t := range p.Tracks {
		ClearTrack(p, t)
	}
}

func ToggleMute(p *engine.Pattern, track int) {
	if p == nil || track < 0 || track >= len(p.Tracks) {
		return
	}
	p.Tracks[track].Mute = !p.Tracks[track].Mute
}

func AdjustTrackVol(p *engine.Pattern, track int, delta float64) {
	if p == nil || track < 0 || track >= len(p.Tracks) {
		return
	}
	p.Tracks[track].Vol = clamp(p.Tracks[track].Vol+delta, 0, 1)
}

func valid(p *engine.Pattern, track, step int) bool {
	if p == nil || p.Steps <= 0 {
		return false
	}
	if track < 0 || track >= len(p.Tracks) {
		return false
	}
	if step < 0 || step >= p.Steps {
		return false
	}
	tr := p.Tracks[track]
	return len(tr.Steps) == p.Steps && len(tr.Vels) == p.Steps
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
