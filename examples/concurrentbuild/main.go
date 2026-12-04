// Command concurrentbuild cancels a catalog build when one of its independent tasks fails.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/goforj/process"
)

// main uses the same executable for the disposable build workers.
func main() {
	if len(os.Args) == 4 && os.Args[1] == "--worker" {
		os.Exit(buildWorker(os.Args[2], os.Args[3]))
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run verifies that failure cancels active work and prevents publishing.
func run() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	directory, err := os.MkdirTemp("", "process-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	runner := process.CheckExit().WithProcessTree().Timeout(10 * time.Second).WaitDelay(time.Second)
	results, err := buildCatalog(ctx, runner, executable, directory)
	var failed *process.InvocationError
	if !errors.As(err, &failed) || failed.Index != 0 || len(results) != 3 || results[0].ExitCode != 7 {
		return fmt.Errorf("expected catalog compilation failure, got %v", err)
	}
	if !errors.Is(results[1].Err, context.Canceled) || !errors.Is(results[2].Err, context.Canceled) {
		return errors.New("build failure did not cancel remaining work")
	}
	if _, err := os.Stat(filepath.Join(directory, "publish")); !os.IsNotExist(err) {
		return errors.New("publish unexpectedly started")
	}
	fmt.Println("catalog failed: exit 7")
	fmt.Println("assets canceled")
	fmt.Println("publish skipped")
	// Output:
	// catalog failed: exit 7
	// assets canceled
	// publish skipped
	return nil
}

// buildCatalog injects execution while keeping the application's concurrency and cancellation policy explicit.
func buildCatalog(ctx context.Context, commands process.Executor, executable, directory string) ([]process.Result, error) {
	return process.NewGroup(2).Using(commands).FailFast().Run(ctx,
		process.Invocation{Name: executable, Args: []string{"--worker", "catalog", directory}},
		process.Invocation{Name: executable, Args: []string{"--worker", "assets", directory}},
		process.Invocation{Name: executable, Args: []string{"--worker", "publish", directory}},
	)
}

// buildWorker waits for its peer before failing so the example proves active and pending cancellation.
func buildWorker(task, directory string) int {
	if err := os.WriteFile(filepath.Join(directory, task), []byte("started"), 0600); err != nil {
		return 1
	}
	if task == "catalog" {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(filepath.Join(directory, "assets")); err == nil {
				return 7
			}
			time.Sleep(5 * time.Millisecond)
		}
		return 1
	}
	time.Sleep(time.Minute)
	return 0
}
