package main

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/goforj/process"
	"github.com/goforj/process/processtest"
)

// TestPreviewLifecycle exercises the application's real readiness and cleanup policy with an isolated fake.
func TestPreviewLifecycle(t *testing.T) {
	for _, workFails := range []bool{false, true} {
		child := processtest.NewChild(4096)
		if err := child.Emit(process.OutputChunk{Stream: process.StdoutStream, Text: "preview "}); err != nil {
			t.Fatal(err)
		}
		if err := child.Emit(process.OutputChunk{Stream: process.StdoutStream, Text: "ready\n"}); err != nil {
			t.Fatal(err)
		}
		var fake processtest.Fake
		fake.RespondStart("preview", []string{"--worker", "address"}, child, nil)
		failure := errors.New("request failed")
		worked := false
		err := withPreview(context.Background(), &fake, "preview", "address", func() error {
			worked = true
			// A completed fake supplies the service's final outcome independently of output.
			child.Complete(process.Result{})
			if workFails {
				return failure
			}
			return nil
		})
		if !worked || errors.Is(err, failure) != workFails {
			t.Fatal(worked, err)
		}
		select {
		case <-child.Done():
		default:
			t.Fatal("service not collected")
		}
		want := []processtest.Call{{Name: "preview", Args: []string{"--worker", "address"}}}
		if !reflect.DeepEqual(fake.Calls(), want) {
			t.Fatal(fake.Calls())
		}
	}
	// A requested stop can produce a positive native exit status without an execution error.
	child := processtest.NewChild(4096)
	if err := child.Emit(process.OutputChunk{Stream: process.StdoutStream, Text: "preview ready"}); err != nil {
		t.Fatal(err)
	}
	var fake processtest.Fake
	fake.QueueStart(child, nil)
	starter := previewStarter(func(ctx context.Context, name string, args ...string) (process.Child, error) {
		if _, err := fake.Start(ctx, name, args...); err != nil {
			return nil, err
		}
		return explicitStopChild{child}, nil
	})
	if err := withPreview(context.Background(), starter, "preview", "address", func() error { return nil }); err != nil {
		t.Fatal(err)
	}
}

// explicitStopChild reproduces a positive exit status from an intentional native stop.
type explicitStopChild struct{ *processtest.Child }

// Stop completes the fake with the native forced-stop status without launching a program.
func (c explicitStopChild) Stop(context.Context, time.Duration) (process.Result, error) {
	c.Complete(process.Result{ExitCode: 1})
	return c.Wait()
}

// TestPreviewReadinessFailure collects a child that exits before becoming ready.
func TestPreviewReadinessFailure(t *testing.T) {
	child := processtest.NewChild(4096)
	child.Complete(process.Result{ExitCode: 7})
	var fake processtest.Fake
	fake.RespondStart("preview", []string{"--worker", "address"}, child, nil)
	err := withPreview(context.Background(), &fake, "preview", "address", func() error { t.Fatal("unready service was used"); return nil })
	var exit *process.ExitError
	if !errors.As(err, &exit) || exit.Result.ExitCode != 7 {
		t.Fatal(err)
	}
}

// previewStarter adapts a scoped startup response for capability and failure tests.
type previewStarter func(context.Context, string, ...string) (process.Child, error)

// Start leaves startup behavior under test control without changing package state.
func (s previewStarter) Start(ctx context.Context, name string, args ...string) (process.Child, error) {
	return s(ctx, name, args...)
}

// basicChild exposes only the required lifecycle contract.
type basicChild struct{ process.Child }

// observedChild adds output without promising bounded stopping.
type observedChild struct {
	process.Child
	process.OutputSource
}

// TestPreviewRequiredCapabilities cancels started children when an optional capability is absent.
func TestPreviewRequiredCapabilities(t *testing.T) {
	for _, capability := range []string{"observation", "stopping"} {
		t.Run(capability, func(t *testing.T) {
			child := processtest.NewChild(4096)
			var fake processtest.Fake
			fake.QueueStart(child, nil)
			starter := previewStarter(func(ctx context.Context, name string, args ...string) (process.Child, error) {
				running, err := fake.Start(ctx, name, args...)
				if err != nil {
					return nil, err
				}
				if capability == "observation" {
					return basicChild{running}, nil
				}
				return observedChild{running, child}, nil
			})
			err := withPreview(context.Background(), starter, "preview", "address", func() error { t.Fatal("unsupported child was used"); return nil })
			if err == nil || !strings.Contains(err.Error(), capability) {
				t.Fatal(err)
			}
			select {
			case <-child.Done():
			case <-time.After(time.Second):
				t.Fatal("unsupported child was not canceled")
			}
		})
	}
}

// TestPreviewStartupFailure keeps startup diagnostics intact without invoking application work.
func TestPreviewStartupFailure(t *testing.T) {
	failure := errors.New("preview executable missing")
	var fake processtest.Fake
	fake.QueueStart(nil, failure)
	err := withPreview(context.Background(), &fake, "preview", "address", func() error { t.Fatal("failed service was used"); return nil })
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
}
