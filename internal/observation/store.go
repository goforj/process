// Package observation shares bounded output semantics between native execution and fakes.
package observation

import (
	"context"
	"errors"
	"io"
	"iter"
	"strings"
	"sync"
)

// ErrUnavailable reports observation disabled at construction.
var ErrUnavailable = errors.New("process: enable ObserveOutput before starting")

// ErrLost reports a reader falling behind retained output.
var ErrLost = errors.New("process: observed output history was exceeded")

// entry orders retained values independently of reader scheduling.
type entry[T any] struct {
	value    T
	sequence uint64
}

// Store bounds output payload and metadata without blocking the producer.
// A nil store intentionally represents disabled observation.
type Store[T any] struct {
	mu       sync.Mutex
	limit    int
	bytes    int
	next     uint64
	entries  []entry[T]
	changed  chan struct{}
	finished bool
	size     func(T) int
	tail     func(T, int) T
	source   func(T) string
	text     func(T) string
}

// New retains immutable values using caller-supplied accessors. Nonpositive limits disable observation.
func New[T any](limit int, size func(T) int, tail func(T, int) T, source func(T) string, text func(T) string) *Store[T] {
	if limit <= 0 {
		return nil
	}
	return &Store[T]{limit: limit, changed: make(chan struct{}), size: size, tail: tail, source: source, text: text}
}

// Append retains a bounded suffix and never waits for readers.
func (b *Store[T]) Append(value T) {
	if b == nil || b.size(value) == 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.size(value) > b.limit {
		value = b.tail(value, b.limit)
		b.next++
	}
	b.entries = append(b.entries, entry[T]{value: value, sequence: b.next})
	b.next++
	b.bytes += b.size(value)
	for b.bytes > b.limit || len(b.entries) > 1024 {
		b.bytes -= b.size(b.entries[0].value)
		copy(b.entries, b.entries[1:])
		b.entries[len(b.entries)-1] = entry[T]{}
		b.entries = b.entries[:len(b.entries)-1]
	}
	close(b.changed)
	b.changed = make(chan struct{})
}

// Close wakes readers after all writes and before the final lifecycle result is published.
func (b *Store[T]) Close() {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.finished = true
	close(b.changed)
}

// read snapshots one immutable value or a notification without retaining locks across user code.
func (b *Store[T]) read(cursor uint64) (T, <-chan struct{}, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	var zero T
	if cursor < b.next {
		for _, entry := range b.entries {
			if entry.sequence == cursor {
				return entry.value, nil, nil
			}
		}
		return zero, nil, ErrLost
	}
	if b.finished {
		return zero, nil, io.EOF
	}
	return zero, b.changed, nil
}

// Chunks replays history with an independent cursor and explicit cancellation and loss errors.
func (b *Store[T]) Chunks(ctx context.Context) iter.Seq2[T, error] {
	if ctx == nil {
		ctx = context.Background()
	}
	return func(yield func(T, error) bool) {
		var zero T
		if b == nil {
			yield(zero, ErrUnavailable)
			return
		}
		var cursor uint64
		for {
			if err := ctx.Err(); err != nil {
				yield(zero, err)
				return
			}
			chunk, changed, err := b.read(cursor)
			if errors.Is(err, io.EOF) {
				return
			}
			if err != nil {
				yield(zero, err)
				return
			}
			if changed == nil {
				if !yield(chunk, nil) {
					return
				}
				cursor++
				continue
			}
			select {
			case <-ctx.Done():
			case <-changed:
			}
		}
	}
}

// WaitFor matches across write boundaries without combining separate streams or stages.
func (b *Store[T]) WaitFor(ctx context.Context, text string) error {
	if b == nil {
		return ErrUnavailable
	}
	if text == "" || len(text) > b.limit {
		return errors.New("process: output marker must fit the observation budget and be nonempty")
	}
	tails := make(map[string]string)
	for chunk, err := range b.Chunks(ctx) {
		if err != nil {
			return err
		}
		key := b.source(chunk)
		combined := tails[key] + b.text(chunk)
		if strings.Contains(combined, text) {
			return nil
		}
		keep := min(len(combined), len(text)-1)
		tails[key] = strings.Clone(combined[len(combined)-keep:])
	}
	return io.EOF
}
