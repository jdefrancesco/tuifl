package synth

type Instrument int

const (
	InstKick Instrument = iota
	InstSnare
	InstHat
	InstBass
	InstLead
	InstClap
	InstTom
	InstPerc
)

func (i Instrument) String() string {
	switch i {
	case InstKick:
		return "kick"
	case InstSnare:
		return "snare"
	case InstHat:
		return "hat"
	case InstBass:
		return "bass"
	case InstLead:
		return "lead"
	case InstClap:
		return "clap"
	case InstTom:
		return "tom"
	case InstPerc:
		return "perc"
	default:
		return "???"
	}
}

func (i Instrument) Next() Instrument { return Instrument((int(i) + 1) % 8) }
func (i Instrument) Prev() Instrument { return Instrument((int(i) + 8 - 1) % 8) }

func NewVoice(inst Instrument, sampleRate int, vol float64, note int) Voice {
	switch inst {
	case InstKick:
		return NewKick(sampleRate, vol)
	case InstSnare:
		return NewSnare(sampleRate, vol)
	case InstHat:
		return NewHat(sampleRate, vol)
	case InstBass:
		return NewBass(sampleRate, vol, note)
	case InstLead:
		return NewLead(sampleRate, vol, note)
	case InstClap:
		return NewClap(sampleRate, vol)
	case InstTom:
		return NewTom(sampleRate, vol, note)
	case InstPerc:
		return NewPerc(sampleRate, vol)
	default:
		return NewHat(sampleRate, vol)
	}
}
