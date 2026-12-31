package process

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
)

// StreamJSON starts the command on iteration and decodes successive JSON values
// from the last stage's stdout. A JSON array is one value. Each iteration starts
// a new execution. Output is not retained in Result. A nonzero selected exit
// status yields an ExitError after any complete records. Breaking the loop
// cancels and waits for the pipeline. Use WithProcessTree for descendants.
// @group Decoding
//
// Example: consume two JSON records
//
//	type User struct { Name string }
//	cmd := process.Command("printf", "%s\n", `{"Name":"Alice"}`, `{"Name":"Bob"}`)
//	for user, err := range cmd.StreamJSON[User](context.Background()) {
//		if err != nil {
//			return err
//		}
//		fmt.Println(user.Name)
//		// Output:
//		// Alice
//		// Bob
//	}
func (c *Cmd) StreamJSON[T any](ctx context.Context) iter.Seq2[T, error] {
	if ctx == nil {
		ctx = context.Background()
	}
	return func(yield func(T, error) bool) {
		var zero T
		if err := ctx.Err(); err != nil {
			yield(zero, err)
			return
		}
		reader, writer := io.Pipe()
		cmd, cancel := c.streamPipeline(writer)
		stop := context.AfterFunc(ctx, cancel)
		interrupted := errors.New("process: interrupted JSON stream")
		var runErr error
		done := make(chan struct{})
		go func() {
			defer close(done)
			result, err := cmd.Run()
			runErr = result.EnsureSuccessful()
			// Only a normal end of stdout can delimit a trailing JSON number.
			// An output limit or cancellation may have cut it between digits.
			if err != nil {
				writer.CloseWithError(interrupted)
				return
			}
			writer.Close()
		}()
		defer func() {
			stop()
			cancel()
			reader.Close()
			<-done
		}()
		decoder := json.NewDecoder(reader)
		for index := 0; ; index++ {
			var item T
			err := decoder.Decode(&item)
			if ctx.Err() != nil {
				yield(zero, ctx.Err())
				return
			}
			if err == io.EOF || err == interrupted {
				<-done
				if runErr != nil {
					yield(zero, runErr)
				}
				return
			}
			if err != nil {
				yield(zero, fmt.Errorf("process: JSON record %d: %w", index, err))
				return
			}
			if !yield(item, nil) {
				return
			}
		}
	}
}

// streamPipeline isolates execution state so the original command keeps its
// writers, context deadlines, buffering and exit policy for later calls.
func (c *Cmd) streamPipeline(out io.Writer) (*Cmd, context.CancelFunc) {
	var root, last *Cmd
	var cancels []context.CancelFunc
	for src := c.rootCmd(); src != nil; src = src.next {
		stage := *src
		stage.next = nil
		stage.disableBuffering = true
		ctx, cancel := context.WithCancel(src.ctxOrBackground())
		stage.ctx = ctx
		cancels = append(cancels, cancel)
		if root == nil {
			root = &stage
		} else {
			last.next = &stage
		}
		stage.root = root
		last = &stage
	}
	if last.stdoutW != nil {
		out = io.MultiWriter(last.stdoutW, out)
	}
	last.stdoutW = out
	// Keep process exit status separate from failures that interrupt output.
	root.checkExit = false
	return root, func() {
		for _, cancel := range cancels {
			cancel()
		}
	}
}
