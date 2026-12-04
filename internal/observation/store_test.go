package observation

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

// sample separates streams for contract tests without subprocess scheduling.
type sample struct{ source, text string }

// store configures immutable text observation with a fixed byte budget.
func store(limit int) *Store[sample] {
	return New(limit, func(s sample) int { return len(s.text) }, func(s sample, n int) sample { s.text = strings.Clone(s.text[len(s.text)-n:]); return s }, func(s sample) string { return s.source }, func(s sample) string { return s.text })
}

// TestReplayAndMarkers preserves split markers and never joins unrelated streams.
func TestReplayAndMarkers(t *testing.T) {
	s := store(128)
	s.Append(sample{"stdout", "rea"})
	s.Append(sample{"stderr", "dy"})
	s.Append(sample{"stdout", "dy\n"})
	if err := s.WaitFor(nil, "ready"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	for range 2 {
		var text string
		for chunk, err := range s.Chunks(nil) {
			if err != nil {
				t.Fatal(err)
			}
			text += chunk.text
		}
		if text != "readydy\n" {
			t.Fatal(text)
		}
	}
	for range s.Chunks(nil) {
		break
	}
	for _, marker := range []string{"", "marker larger than budget" + strings.Repeat("x", 128)} {
		if err := s.WaitFor(nil, marker); err == nil {
			t.Fatal("invalid marker accepted")
		}
	}
	if err := s.WaitFor(nil, "missing"); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	separate := store(32)
	separate.Append(sample{"a", "rea"})
	separate.Append(sample{"b", "dy"})
	separate.Close()
	if err := separate.WaitFor(nil, "ready"); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

// TestObservationDisabledAndLoss makes disabled and evicted history explicit.
func TestObservationDisabledAndLoss(t *testing.T) {
	disabled := store(0)
	disabled.Append(sample{})
	disabled.Close()
	for _, err := range disabled.Chunks(nil) {
		if !errors.Is(err, ErrUnavailable) {
			t.Fatal(err)
		}
	}
	if err := disabled.WaitFor(nil, "ready"); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	for _, large := range []bool{false, true} {
		s := store(3)
		s.Append(sample{})
		if large {
			s.Append(sample{"a", "abcdef"})
		} else {
			s.Append(sample{"a", "ab"})
			s.Append(sample{"a", "cd"})
		}
		if err := s.WaitFor(nil, "cd"); !errors.Is(err, ErrLost) {
			t.Fatal(err)
		}
		s.Close()
	}
	s := store(4096)
	for range 1025 {
		s.Append(sample{"a", "x"})
	}
	if err := s.WaitFor(nil, "x"); !errors.Is(err, ErrLost) {
		t.Fatal(err)
	}
	if len(s.entries) > 1024 || s.bytes > 4096 {
		t.Fatal("unbounded observation")
	}
	s.Close()
}

// TestReaderCancellationAndNotification never cancels a producer or waits for a slow reader.
func TestReaderCancellationAndNotification(t *testing.T) {
	s := store(32)
	done := make(chan error, 1)
	ctx, cancel := context.WithCancel(context.Background())
	go func() { done <- s.WaitFor(ctx, "ready") }()
	time.Sleep(5 * time.Millisecond)
	s.Append(sample{"a", "ready"})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := s.WaitFor(ctx, "ready"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ctx, cancel = context.WithCancel(context.Background())
	go func() { done <- s.WaitFor(ctx, "missing") }()
	time.Sleep(5 * time.Millisecond)
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	s.Close()
	empty := store(4)
	empty.Close()
	if err := empty.WaitFor(nil, "x"); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}
