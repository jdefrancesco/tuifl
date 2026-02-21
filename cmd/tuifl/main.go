package main

import (
	"log"

	"github.com/jdefrancesco/tuifl/internal/app"
	"github.com/jdefrancesco/tuifl/internal/audio/engine"
)

func main() {
	eng, err := engine.New(engine.Config{
		SampleRate: 44100,
		Channels:   2,
		BitDepth:   16,
		Buffer:     512,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer eng.Close()

	m := app.NewModel(eng) // eng satisfies engine.Transport
	if err := app.Run(m); err != nil {
		log.Fatal(err)
	}
}
