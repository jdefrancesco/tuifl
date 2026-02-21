package synth

type Voice interface {
	Next() (l, r float64, alive bool)
}
