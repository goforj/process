package process

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"
)

// TestStreamJSON verifies replay, pipeline routing and reuse of the original writers.
func TestStreamJSON(t *testing.T) {
	var mirror bytes.Buffer
	cmd := helperPipe(helperCommand("echo", "1 2"), "cat").StdoutWriter(&mirror)
	seq := cmd.StreamJSON[int](nil)
	for range 2 {
		var items []int
		for item, err := range seq {
			if err != nil {
				t.Fatal(err)
			}
			items = append(items, item)
		}
		if !slices.Equal(items, []int{1, 2}) {
			t.Fatal(items)
		}
	}
	if mirror.String() != "1 21 2" {
		t.Fatal(mirror.String())
	}
	result, err := cmd.Run()
	if err != nil || result.Stdout != "1 2" {
		t.Fatal(result, err)
	}
}

// TestStreamJSONStop checks that the first record arrives before exit and break reaps a sleeping child.
func TestStreamJSONStop(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for n, err := range helperCommand("emit-hold", "42\n").StreamJSON[int](ctx) {
		if err != nil || n != 42 {
			t.Fatal(n, err)
		}
		break
	}
	if ctx.Err() != nil {
		t.Fatal(ctx.Err())
	}
}

// TestStreamJSONFailures checks partial success, startup errors and typed error propagation.
func TestStreamJSONFailures(t *testing.T) {
	for _, tc := range []struct {
		name    string
		cmd     *Cmd
		records int
	}{
		{"exit", helperCommand("input-exit", "7").StdinString("1").CheckExit(), 1},
		{"malformed", helperCommand("emit-hold", "1 ?"), 1},
		{"start", Command("process-missing-stream-binary"), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			var failure error
			count := 0
			for n, err := range tc.cmd.StreamJSON[int](ctx) {
				if failure != nil {
					t.Fatal("continued after error")
				}
				if err != nil {
					failure = err
					continue
				}
				if n != 1 {
					t.Fatal(n)
				}
				count++
			}
			if count != tc.records || failure == nil || ctx.Err() != nil {
				t.Fatal(count, failure)
			}
			var status *ExitError
			var syntax *json.SyntaxError
			if tc.name == "exit" && (!errors.As(failure, &status) || status.Result.ExitCode != 7) {
				t.Fatal(failure)
			}
			if tc.name == "malformed" && !errors.As(failure, &syntax) {
				t.Fatal(failure)
			}
		})
	}
}

// TestStreamJSONCancellation covers both cancellation before launch and cancellation during decoding.
func TestStreamJSONCancellation(t *testing.T) {
	for _, early := range []bool{true, false} {
		ctx, cancel := context.WithCancel(context.Background())
		if early {
			cancel()
		}
		var failure error
		for _, err := range helperCommand("emit-hold", "1\n").StreamJSON[int](ctx) {
			cancel()
			failure = err
		}
		cancel()
		if !errors.Is(failure, context.Canceled) {
			t.Fatal(failure)
		}
	}
}

// TestStreamJSONLimit checks that a truncated number is never emitted as a smaller value.
func TestStreamJSONLimit(t *testing.T) {
	for _, text := range []string{"12345", `{"x":1}`} {
		var failure error
		for value, err := range helperCommand("echo", text).OutputLimit(2).StreamJSON[any](t.Context()) {
			if err == nil {
				t.Errorf("yielded incomplete record %v", value)
			}
			failure = err
		}
		var limit *OutputLimitError
		if !errors.As(failure, &limit) {
			t.Errorf("lost output limit: %v", failure)
		}
	}
}
