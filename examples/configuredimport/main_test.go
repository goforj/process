package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/goforj/process"
	"github.com/goforj/process/processtest"
)

// TestImportPolicy checks per-request configuration and command selection without launching the validator.
func TestImportPolicy(t *testing.T) {
	var fake processtest.Fake
	fake.Respond("validator", []string{"--validate"}, process.Result{Stdout: "validated 2 products\n"})
	var settings process.Settings
	executors := func(runner process.Runner) process.Executor {
		settings = runner.Settings()
		return &fake
	}
	input := "name,price\nCoffee,12\nTea,8\n"
	output, err := validateProducts(context.Background(), executors, "validator", "imports", input)
	if err != nil || output != "validated 2 products" {
		t.Fatal(output, err)
	}
	if settings.Dir != "imports" || settings.Input != input || settings.Timeout != 30*time.Second ||
		settings.OutputLimit != 4096 || !settings.CheckExit || settings.Env["MODE"] != "validate" {
		t.Fatalf("unexpected import policy: %+v", settings)
	}
	want := []processtest.Call{{Name: "validator", Args: []string{"--validate"}}}
	if !reflect.DeepEqual(fake.Calls(), want) {
		t.Fatal(fake.Calls())
	}
}

// TestImportFailure preserves a scripted execution failure at the same application boundary.
func TestImportFailure(t *testing.T) {
	failure := &process.ExitError{Result: process.Result{ExitCode: 2}}
	var fake processtest.Fake
	fake.Queue(process.Result{ExitCode: 2, Err: failure})
	executors := func(process.Runner) process.Executor { return &fake }
	output, err := validateProducts(context.Background(), executors, "validator", "imports", "bad input")
	if output != "" || !errors.Is(err, failure) {
		t.Fatal(output, err)
	}
}
