// Command cancelableinput closes its owned input stream when execution is canceled.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/goforj/process"
)

// main reports failures after the input source and subprocess have been collected.
func main() {
	if len(os.Args) == 2 && os.Args[1] == "--worker" {
		if _, err := io.ReadFull(os.Stdin, make([]byte, len("catalog\n"))); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("input received")
		// Remaining alive makes the owner's execution cancellation observable on every platform.
		time.Sleep(time.Minute)
		return
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run releases a blocked input Read without closing a reader borrowed from another owner.
func run() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	// This application created the pipe, so it owns closing the source on cancellation.
	stopClosing := context.AfterFunc(ctx, func() { _ = reader.CloseWithError(ctx.Err()) })
	defer stopClosing()
	ready := make(chan struct{}, 1)
	fed := make(chan error, 1)
	go func() {
		_, err := io.WriteString(writer, "catalog\n")
		if err == nil {
			select {
			case <-ready:
			case <-ctx.Done():
			}
		}
		cancel()
		fed <- err
	}()
	result, runErr := process.Command(executable, "--worker").WithContext(ctx).
		StdinReader(reader).
		OnExecCmd(func(cmd *exec.Cmd) { cmd.WaitDelay = 250 * time.Millisecond }).
		OnStdout(func(line string) {
			if line == "input received" {
				select {
				case ready <- struct{}{}:
				default:
				}
			}
		}).Run()
	cancel()
	feedErr := <-fed
	if !errors.Is(runErr, context.Canceled) {
		return fmt.Errorf("expected execution cancellation, got %v", runErr)
	}
	if feedErr != nil {
		return feedErr
	}
	if !strings.Contains(result.Stdout, "input received") {
		return errors.New("worker never received input")
	}
	fmt.Println("input stream canceled")
	fmt.Println("child collected")
	// Output:
	// input stream canceled
	// child collected
	return nil
}
