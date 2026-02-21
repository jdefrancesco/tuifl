package engine

import (
	"io"
	"sync"
)

// pcmStream is a tiny thread-safe byte queue.
// - Writer side: engine writes PCM chunks into it.
// - Reader side: oto.Player reads from it.
// If there isn't enough data, Read fills the rest with zeros (silence)
// to avoid stalling audio.
type pcmStream struct {
	mu  sync.Mutex
	buf []byte
	cap int
}

func newPCMStream(capBytes int) *pcmStream {
	if capBytes < 4096 {
		capBytes = 4096
	}
	return &pcmStream{cap: capBytes}
}

func (s *pcmStream) Read(p []byte) (int, error) {
	s.mu.Lock()
	n := copy(p, s.buf)
	if n > 0 {
		// consume
		copy(s.buf, s.buf[n:])
		s.buf = s.buf[:len(s.buf)-n]
	}
	s.mu.Unlock()

	// If underrun, fill remainder with silence.
	for i := n; i < len(p); i++ {
		p[i] = 0
	}
	return len(p), nil
}

func (s *pcmStream) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Append
	s.buf = append(s.buf, p...)

	// If over capacity, drop oldest bytes (keeps latency bounded).
	if len(s.buf) > s.cap {
		over := len(s.buf) - s.cap
		copy(s.buf, s.buf[over:])
		s.buf = s.buf[:s.cap]
	}

	return len(p), nil
}

var _ io.Reader = (*pcmStream)(nil)
