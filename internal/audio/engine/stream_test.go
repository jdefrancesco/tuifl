package engine

import "testing"

func TestPCMStreamReadUnderrunFillsSilence(t *testing.T) {
	s := newPCMStream(64)
	buf := make([]byte, 10)

	n, err := s.Read(buf)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if n != len(buf) {
		t.Fatalf("expected n=%d, got %d", len(buf), n)
	}
	for i, b := range buf {
		if b != 0 {
			t.Fatalf("expected silence at %d, got %d", i, b)
		}
	}
}

func TestPCMStreamWriteThenReadConsumesBytes(t *testing.T) {
	s := newPCMStream(64)
	_, _ = s.Write([]byte{1, 2, 3, 4})

	buf := make([]byte, 6)
	_, _ = s.Read(buf)
	want := []byte{1, 2, 3, 4, 0, 0}
	for i := range want {
		if buf[i] != want[i] {
			t.Fatalf("at %d: got %d want %d", i, buf[i], want[i])
		}
	}

	// second read should be all zeros
	buf2 := make([]byte, 4)
	_, _ = s.Read(buf2)
	for i, b := range buf2 {
		if b != 0 {
			t.Fatalf("expected silence at %d, got %d", i, b)
		}
	}
}

func TestPCMStreamCapacityDropsOldest(t *testing.T) {
	// newPCMStream enforces a minimum capacity of 4096 bytes.
	capBytes := 4096
	s := newPCMStream(capBytes)

	data := make([]byte, capBytes+4)
	for i := range data {
		data[i] = byte(i % 256)
	}
	_, _ = s.Write(data)

	buf := make([]byte, capBytes)
	_, _ = s.Read(buf)

	// Should keep the last capBytes bytes of data (i.e. drop the first 4).
	for i := 0; i < 32; i++ {
		want := byte((i + 4) % 256)
		if buf[i] != want {
			t.Fatalf("at %d: got %d want %d", i, buf[i], want)
		}
	}
	lastWant := data[len(data)-1]
	if buf[len(buf)-1] != lastWant {
		t.Fatalf("last byte: got %d want %d", buf[len(buf)-1], lastWant)
	}
}
