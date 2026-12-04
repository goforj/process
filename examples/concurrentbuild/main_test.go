package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/goforj/process"
	"github.com/goforj/process/processtest"
)

// coordinatedBuild holds the failing response until its sibling is running.
type coordinatedBuild struct {
	fake    processtest.Fake
	started chan struct{}
	once    sync.Once
}

// Run models scheduling without launching binaries or relying on sleeps.
func (b *coordinatedBuild) Run(ctx context.Context, name string, args ...string) (process.Result, error) {
	if args[1] == "catalog" {
		select {
		case <-b.started:
		case <-ctx.Done():
		}
	} else {
		b.once.Do(func() { close(b.started) })
		<-ctx.Done()
	}
	return b.fake.Run(ctx, name, args...)
}

// TestBuildCancellation exercises the real application group with exact fake responses.
func TestBuildCancellation(t *testing.T) {
	commands := &coordinatedBuild{started: make(chan struct{})}
	failure := &process.ExitError{Result: process.Result{ExitCode: 7}}
	commands.fake.Respond("builder", []string{"--worker", "catalog", "workspace"}, process.Result{ExitCode: 7, Err: failure})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	results, err := buildCatalog(ctx, commands, "builder", "workspace")
	if !errors.Is(err, failure) || len(results) != 3 || results[0].ExitCode != 7 {
		t.Fatal(results, err)
	}
	if !errors.Is(results[1].Err, context.Canceled) || !errors.Is(results[2].Err, context.Canceled) {
		t.Fatal(results)
	}
	for _, call := range commands.fake.Calls() {
		if call.Args[1] == "publish" {
			t.Fatal("publish was not skipped")
		}
	}
}
