package process

import (
	"context"
	"encoding/json"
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
		var runErr error
		done := make(chan struct{})
		go func() {
			defer close(done)
			_, runErr = cmd.Run()
			// A final JSON number needs EOF to delimit it even if the command failed.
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
			if err == io.EOF {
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
	return root.CheckExit(), func() {
		for _, cancel := range cancels {
			cancel()
		}
	}
}
