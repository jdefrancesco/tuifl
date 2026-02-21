package engine

import "github.com/jdefrancesco/tuifl/internal/audio/synth"

type Track struct {
	Name string

	Inst synth.Instrument

	Vol  float64
	Mute bool

	Steps []bool
	Vels  []float64 // 0..1, same length as Steps

	Note int // MIDI-ish note number for pitched instruments
}

type Pattern struct {
	Steps  int
	Tracks []Track
}

func DefaultPattern(tracks, steps int) Pattern {
	if tracks < 1 {
		tracks = 1
	}
	if steps < 1 {
		steps = 16
	}

	names := []string{"Kick", "Snare", "Hat", "Bass", "Lead", "Clap", "Tom", "Perc"}
	insts := []synth.Instrument{
		synth.InstKick, synth.InstSnare, synth.InstHat, synth.InstBass,
		synth.InstLead, synth.InstClap, synth.InstTom, synth.InstPerc,
	}

	p := Pattern{
		Steps:  steps,
		Tracks: make([]Track, tracks),
	}

	for t := 0; t < tracks; t++ {
		name := "Track"
		if t < len(names) {
			name = names[t]
		}
		inst := synth.InstHat
		if t < len(insts) {
			inst = insts[t]
		}

		p.Tracks[t] = Track{
			Name:  name,
			Inst:  inst,
			Vol:   0.9,
			Mute:  false,
			Steps: make([]bool, steps),
			Vels:  make([]float64, steps),
			Note:  48 + t,
		}
	}

	return p
}
