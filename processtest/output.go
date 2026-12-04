package processtest

import (
	"context"
	"iter"
	"os"
	"strconv"
	"strings"

	"github.com/goforj/process"
	"github.com/goforj/process/internal/observation"
)

// NewChild creates a manually completed child with optional bounded output history.
// Nonpositive bytes disable observation, matching native ObserveOutput settings.
func NewChild(bytes int) *Child {
	return &Child{output: observation.New(bytes, func(chunk process.OutputChunk) int { return len(chunk.Text) }, func(chunk process.OutputChunk, size int) process.OutputChunk {
		chunk.Text = strings.Clone(chunk.Text[len(chunk.Text)-size:])
		return chunk
	}, func(chunk process.OutputChunk) string { return strconv.Itoa(chunk.Stage) + ":" + string(chunk.Stream) }, func(chunk process.OutputChunk) string { return chunk.Text })}
}

// Emit supplies background output without launching a program. It does not change
// the final Result; Complete supplies that outcome separately. Emit after completion
// returns os.ErrProcessDone. NewChild must enable observation before Emit.
func (c *Child) Emit(chunk process.OutputChunk) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.finished {
		return os.ErrProcessDone
	}
	if c.output == nil {
		return process.ErrOutputUnavailable
	}
	c.output.Append(chunk)
	return nil
}

// Chunks uses the native observation contract, including cancellation and bounded history.
func (c *Child) Chunks(ctx context.Context) iter.Seq2[process.OutputChunk, error] {
	return c.output.Chunks(ctx)
}

// WaitForOutput uses the native marker-matching contract over emitted chunks.
func (c *Child) WaitForOutput(ctx context.Context, text string) error {
	return c.output.WaitFor(ctx, text)
}

var _ process.OutputSource = (*Child)(nil)
