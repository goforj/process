package process

import (
	"context"
	"iter"
	"strconv"
	"strings"

	"github.com/goforj/process/internal/observation"
)

// Stream identifies the output channel before terminal streams are merged.
type Stream string

const (
	// StdoutStream identifies standard output.
	StdoutStream Stream = "stdout"
	// StderrStream identifies standard error.
	StderrStream Stream = "stderr"
	// TerminalStream identifies merged pseudo-terminal output.
	TerminalStream Stream = "terminal"
)

// OutputChunk retains one observed write and its pipeline stage index.
// Text may contain binary data, partial lines, or several lines.
type OutputChunk struct {
	// Stream identifies stdout, stderr, or merged terminal output.
	Stream Stream
	// Text retains the bytes from one observed write.
	Text string
	// Stage is the zero-based pipeline stage index.
	Stage int
}

// ErrOutputUnavailable reports that observation was not enabled before execution.
var ErrOutputUnavailable = observation.ErrUnavailable

// ErrOutputLost reports that an observer fell behind the bounded retained history.
var ErrOutputLost = observation.ErrLost

// outputBuffer keeps observation storage private while sharing its contract with fakes.
type outputBuffer = observation.Store[OutputChunk]

// newOutputBuffer supplies immutable stream chunks to the bounded store.
func newOutputBuffer(limit int) *outputBuffer {
	return observation.New(limit, func(chunk OutputChunk) int { return len(chunk.Text) }, func(chunk OutputChunk, size int) OutputChunk {
		chunk.Text = strings.Clone(chunk.Text[len(chunk.Text)-size:])
		return chunk
	}, func(chunk OutputChunk) string { return strconv.Itoa(chunk.Stage) + ":" + string(chunk.Stream) }, func(chunk OutputChunk) string { return chunk.Text })
}

// OutputSource is optional output observation on native and fake background children.
type OutputSource interface {
	Chunks(context.Context) iter.Seq2[OutputChunk, error]
	WaitForOutput(context.Context, string) error
}

// ObserveOutput returns a runner that retains at most bytes for background observers.
// Result capture is independent. Nonpositive values disable observation. Slow readers
// receive ErrOutputLost; they never block the process or silently miss output.
// @group Runner
//
// Example: share output observation settings
//
//	child, err := process.NewRunner().ObserveOutput(4096).Start(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	if err := child.WaitForOutput(context.Background(), "go version"); err != nil {
//		return err
//	}
//	_, err = child.Wait()
//	if err != nil {
//		return err
//	}
//	fmt.Println("version observed")
//	// Output:
//	// version observed
func (r Runner) ObserveOutput(bytes int) Runner { r.observeOutput = bytes; return r }

// ObserveOutput creates fresh runner settings with bounded output observation.
// @group Streaming
//
// Example: observe a background command
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//	child, err := process.ObserveOutput(4096).Start(ctx, "go", "version")
//	if err != nil {
//		return err
//	}
//	if err := child.WaitForOutput(ctx, "go version"); err != nil {
//		return err
//	}
//	if _, err := child.Wait(); err != nil {
//		return err
//	}
//	fmt.Println("version observed")
//	// Output:
//	// version observed
func ObserveOutput(bytes int) Runner { return (Runner{}).ObserveOutput(bytes) }

// ObserveOutput enables bounded observation for the entire command pipeline.
// Configure it before Start. Nonpositive values disable observation.
// @name Cmd.ObserveOutput
// @group Streaming
//
// Example: observe an advanced command
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//	child := process.Command("go", "version").WithContext(ctx).ObserveOutput(4096).Start()
//	if err := child.WaitForOutput(ctx, "go version"); err != nil {
//		return err
//	}
//	if _, err := child.Wait(); err != nil {
//		return err
//	}
//	fmt.Println("version observed")
//	// Output:
//	// version observed
func (c *Cmd) ObserveOutput(bytes int) *Cmd { c.rootCmd().observeOutput = bytes; return c }

// Chunks iterates from the start of this process's output with an independent cursor.
// Enable ObserveOutput before Start. Cancellation ends this reader without canceling
// execution. History loss is reported as ErrOutputLost. Completed history can be replayed.
// @group Streaming
//
// Example: consume background output
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//	child, err := process.ObserveOutput(4096).DisableBuffering().Start(ctx, "go", "version")
//	if err != nil {
//		return err
//	}
//	var output strings.Builder
//	for chunk, err := range child.Chunks(ctx) {
//		if err != nil { return err }
//		output.WriteString(chunk.Text)
//	}
//	result, err := child.Wait()
//	if err != nil {
//		return err
//	}
//	fmt.Printf("version streamed: %t\ncaptured bytes: %d\n", strings.Contains(output.String(), "go version"), len(result.Stdout))
//	// Output:
//	// version streamed: true
//	// captured bytes: 0
func (p *Process) Chunks(ctx context.Context) iter.Seq2[OutputChunk, error] {
	return p.output.Chunks(ctx)
}

// WaitForOutput waits for text on one stage and stream, including split writes and
// output received before this call. It returns io.EOF if the process closes output
// without a match. A canceled wait does not cancel the process. The marker cannot
// exceed the observation byte budget. Output loss is always reported.
// @group Streaming
//
// Example: wait for background readiness
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//	child, err := process.ObserveOutput(4096).Start(ctx, "go", "version")
//	if err != nil {
//		return err
//	}
//	if err := child.WaitForOutput(ctx, "go version"); err != nil {
//		return err
//	}
//	if _, err := child.Wait(); err != nil {
//		return err
//	}
//	fmt.Println("output matched")
//	// Output:
//	// output matched
func (p *Process) WaitForOutput(ctx context.Context, text string) error {
	return p.output.WaitFor(ctx, text)
}

var _ OutputSource = (*Process)(nil)
