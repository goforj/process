// Command previewservice owns a local preview server through readiness, a request, and shutdown.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/goforj/process"
)

// main reports failures after the application has released its resources.
func main() {
	var err error
	if len(os.Args) == 3 && os.Args[1] == "--worker" {
		err = servePreview(os.Args[2])
	} else {
		err = run()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run sends a real request after the child announces readiness.
func run() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	directory, err := os.MkdirTemp("", "process-preview-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	addressFile := filepath.Join(directory, "address")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	starter := process.ObserveOutput(4096).WithProcessTree().WaitDelay(time.Second).Starter()
	err = withPreview(ctx, starter, executable, addressFile, func() error {
		fmt.Println("preview ready")
		address, err := os.ReadFile(addressFile)
		if err != nil {
			return err
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+string(address)+"/catalog", nil)
		if err != nil {
			return err
		}
		client := &http.Client{Timeout: 3 * time.Second}
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("preview returned HTTP %d", response.StatusCode)
		}
		body, err := io.ReadAll(io.LimitReader(response.Body, 4096))
		if err != nil {
			return err
		}
		fmt.Println(string(body))
		return nil
	})
	if err != nil {
		return err
	}
	fmt.Println("preview stopped")
	// Output:
	// preview ready
	// rendered catalog
	// preview stopped
	return nil
}

// previewChild groups the capabilities this application needs without expanding process.Child.
type previewChild interface {
	process.Child
	process.OutputSource
	process.Stopper
}

// withPreview keeps readiness and cleanup policy at the application boundary.
func withPreview(ctx context.Context, starter process.Starter, executable, addressFile string, work func() error) (err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	running, err := starter.Start(ctx, executable, "--worker", addressFile)
	if err != nil {
		return err
	}
	child, ok := running.(previewChild)
	if !ok {
		return errors.New("preview requires output observation and bounded stopping")
	}
	defer func() {
		// Cleanup must still run when readiness or the request exhausts its context.
		cleanup, release := context.WithTimeout(context.Background(), 3*time.Second)
		defer release()
		completed := false
		select {
		case <-child.Done():
			completed = true
		default:
		}
		result, stopErr := child.Stop(cleanup, 250*time.Millisecond)
		// An already exited service must have succeeded. Forced-stop exit codes vary by platform.
		if completed && stopErr == nil {
			stopErr = result.EnsureSuccessful()
		}
		err = errors.Join(err, stopErr)
	}()
	ready, release := context.WithTimeout(ctx, 5*time.Second)
	defer release()
	if err := child.WaitForOutput(ready, "preview ready"); err != nil {
		return fmt.Errorf("preview readiness: %w", err)
	}
	return work()
}

// servePreview splits its readiness marker and stays alive until its owner stops it.
func servePreview(addressFile string) error {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	if err := os.WriteFile(addressFile, []byte(listener.Addr().String()), 0600); err != nil {
		return err
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "rendered catalog") })
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 3 * time.Second}
	stopped, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	finished := make(chan error, 1)
	go func() { finished <- server.Serve(listener) }()
	if _, err := fmt.Print("preview "); err != nil {
		return err
	}
	if _, err := fmt.Println("ready"); err != nil {
		return err
	}
	select {
	case err := <-finished:
		return err
	case <-stopped.Done():
		cleanup, release := context.WithTimeout(context.Background(), time.Second)
		defer release()
		if err := server.Shutdown(cleanup); err != nil {
			return err
		}
		return nil
	}
}
