package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/goforj/process"
	"github.com/goforj/process/processtest"
)

// TestImportPolicy checks per-request configuration and command selection without launching the validator.
func TestImportPolicy(t *testing.T) {
	var fake processtest.Fake
	fake.Respond("validator", []string{"--validate"}, process.Result{Stdout: "validated 2 products\n"})
	input := "name,price\nCoffee,12\nTea,8\n"
	output, err := validateProducts(context.Background(), fake.Executor, "validator", "imports", input)
	if err != nil || output != "validated 2 products" {
		t.Fatal(output, err)
	}
	fake.AssertRanInOrder(t, processtest.Call{Name: "validator", Args: []string{"--validate"}})
	fake.AssertRanWhere(t, func(call processtest.RecordedCall) bool {
		settings := call.Settings
		return settings != nil && settings.Dir == "imports" && settings.Input == input &&
			settings.Timeout == 30*time.Second && settings.OutputLimit == 4096 &&
			settings.CheckExit && settings.Env["MODE"] == "validate"
	})
}

// TestImportFailure preserves a scripted execution failure at the same application boundary.
func TestImportFailure(t *testing.T) {
	failure := &process.ExitError{Result: process.Result{ExitCode: 2}}
	var fake processtest.Fake
	fake.Queue(process.Result{ExitCode: 2, Err: failure})
	output, err := validateProducts(context.Background(), fake.Executor, "validator", "imports", "bad input")
	if output != "" || !errors.Is(err, failure) {
		t.Fatal(output, err)
	}
}
