package engine

import (
	"encoding/binary"
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/oto/v3"

	"github.com/jdefrancesco/tuifl/internal/audio/dsp"
	"github.com/jdefrancesco/tuifl/internal/audio/synth"
)

type TickMsg struct{}

type Config struct {
	SampleRate int
	Channels   int
	BitDepth   int // 16 only in this demo
	Buffer     int // frames per audio chunk
}

type Transport interface {
	Start()
	Stop()
	SetBPM(int)
	SetPattern(Pattern)
	Playhead() int
}

type Engine struct {
	cfg Config

	ctx    *oto.Context
	player *oto.Player
	stream *pcmStream

	mu      sync.RWMutex
	pattern Pattern

	bpm     atomic.Int64
	running atomic.Bool
	quitCh  chan struct{}
	wg      sync.WaitGroup

	playhead atomic.Int64

	voicesMu sync.Mutex
	voices   []synth.Voice
}

func New(cfg Config) (*Engine, error) {
	if cfg.SampleRate <= 0 || cfg.Channels <= 0 || cfg.Buffer <= 0 {
		return nil, errors.New("invalid engine config")
	}
	if cfg.BitDepth != 16 {
		return nil, errors.New("this demo supports 16-bit output only")
	}

	op := &oto.NewContextOptions{
		SampleRate:   cfg.SampleRate,
		ChannelCount: cfg.Channels,
		Format:       oto.FormatSignedInt16LE,
		// Oto's docs recommend 44100/48000; BufferSize tunes latency.
		BufferSize: time.Duration(float64(cfg.Buffer)/float64(cfg.SampleRate)*float64(time.Second)) * 4,
	}
	ctx, ready, err := oto.NewContext(op)
	if err != nil {
		return nil, err
	}
	<-ready

	// Our stream is a bounded queue of PCM bytes.
	// Cap: ~200ms of audio (stereo 16-bit => 4 bytes per frame).
	bytesPerFrame := cfg.Channels * 2
	capBytes := int(float64(cfg.SampleRate)*0.20) * bytesPerFrame

	stream := newPCMStream(capBytes)

	// Oto v3: NewPlayer takes an io.Reader and returns *oto.Player.
	player := ctx.NewPlayer(stream)

	e := &Engine{
		cfg:     cfg,
		ctx:     ctx,
		player:  player,
		stream:  stream,
		quitCh:  make(chan struct{}),
		voices:  make([]synth.Voice, 0, 64),
		pattern: DefaultPattern(8, 16),
	}
	e.bpm.Store(120)

	// Start the player; it will pull silence until Start() begins writing data.
	e.player.Play()

	return e, nil
}

func (e *Engine) Close() error {
	e.Stop()
	// Player.Close is deprecated/no-op in newer v3, but safe.
	if e.player != nil {
		_ = e.player.Close()
	}
	// Context has no Close in v3.
	return nil
}

func (e *Engine) SetPattern(p Pattern) {
	e.mu.Lock()
	e.pattern = deepCopyPattern(p)
	e.mu.Unlock()
}

func (e *Engine) SetBPM(bpm int) {
	if bpm < 30 {
		bpm = 30
	}
	if bpm > 300 {
		bpm = 300
	}
	e.bpm.Store(int64(bpm))
}

func (e *Engine) Start() {
	if e.running.Swap(true) {
		return
	}
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		e.audioLoop()
	}()
}

func (e *Engine) Stop() {
	if !e.running.Swap(false) {
		return
	}
	close(e.quitCh)
	e.wg.Wait()
	e.quitCh = make(chan struct{})

	e.playhead.Store(0)

	e.voicesMu.Lock()
	e.voices = e.voices[:0]
	e.voicesMu.Unlock()
	// We do NOT close the stream; it will keep producing silence.
}

func (e *Engine) Playhead() int {
	return int(e.playhead.Load())
}

func (e *Engine) audioLoop() {
	sr := float64(e.cfg.SampleRate)
	frames := e.cfg.Buffer
	ch := e.cfg.Channels

	// one chunk of interleaved int16 PCM
	buf := make([]byte, frames*ch*2)

	var sampleIndex int64

	for {
		select {
		case <-e.quitCh:
			return
		default:
		}

		bpm := float64(e.bpm.Load())
		stepsPerBeat := 4.0 // 16 steps per 4/4 bar
		beatsPerSecond := bpm / 60.0
		stepsPerSecond := beatsPerSecond * stepsPerBeat
		secondsPerStep := 1.0 / stepsPerSecond
		samplesPerStep := int64(secondsPerStep * sr)
		if samplesPerStep <= 0 {
			samplesPerStep = 1
		}

		p := e.getPattern()
		if p.Steps <= 0 {
			p.Steps = 16
		}

		curStep := int((sampleIndex / samplesPerStep) % int64(p.Steps))
		prevStep := int(((sampleIndex - int64(frames)) / samplesPerStep) % int64(p.Steps))
		if curStep != prevStep {
			e.playhead.Store(int64(curStep))
			e.triggerStep(p, curStep)
		}

		e.renderFrames(buf, frames)

		// push PCM bytes into stream; oto pulls them via io.Reader
		_, _ = e.stream.Write(buf)

		sampleIndex += int64(frames)
	}
}

func (e *Engine) getPattern() Pattern {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.pattern
}

func (e *Engine) triggerStep(p Pattern, step int) {
	for t := 0; t < len(p.Tracks); t++ {
		tr := p.Tracks[t]
		if tr.Mute {
			continue
		}
		if step < 0 || step >= len(tr.Steps) {
			continue
		}
		if !tr.Steps[step] {
			continue
		}

		stepVel := 1.0
		if len(tr.Vels) == len(tr.Steps) {
			stepVel = tr.Vels[step]
		}
		if stepVel <= 0 {
			continue
		}

		amp := tr.Vol * stepVel
		v := synth.NewVoice(tr.Inst, e.cfg.SampleRate, amp, tr.Note)

		e.voicesMu.Lock()
		e.voices = append(e.voices, v)
		e.voicesMu.Unlock()
	}
}

func (e *Engine) renderFrames(out []byte, frames int) {
	for i := 0; i < frames; i++ {
		var L, R float64

		e.voicesMu.Lock()
		alive := e.voices[:0]
		for _, v := range e.voices {
			sL, sR, ok := v.Next()
			L += sL
			R += sR
			if ok {
				alive = append(alive, v)
			}
		}
		e.voices = alive
		e.voicesMu.Unlock()

		L = dsp.SoftClip(L)
		R = dsp.SoftClip(R)

		il := int16(math.Round(L * 32767.0))
		ir := int16(math.Round(R * 32767.0))

		off := i * e.cfg.Channels * 2
		binary.LittleEndian.PutUint16(out[off:], uint16(il))
		binary.LittleEndian.PutUint16(out[off+2:], uint16(ir))
	}
}

func deepCopyPattern(p Pattern) Pattern {
	out := Pattern{
		Steps:  p.Steps,
		Tracks: make([]Track, len(p.Tracks)),
	}
	for i := range p.Tracks {
		tr := p.Tracks[i]
		out.Tracks[i] = Track{
			Name:  tr.Name,
			Inst:  tr.Inst,
			Vol:   tr.Vol,
			Mute:  tr.Mute,
			Note:  tr.Note,
			Steps: make([]bool, len(tr.Steps)),
			Vels:  make([]float64, len(tr.Vels)),
		}
		copy(out.Tracks[i].Steps, tr.Steps)
		copy(out.Tracks[i].Vels, tr.Vels)
	}
	return out
}
