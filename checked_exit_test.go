package process

import (
	"encoding/json"
	"errors"
	"strconv"
	"testing"
)

// TestCheckedExitExecution applies the same policy to synchronous, output, and background paths.
func TestCheckedExitExecution(t *testing.T) {
	for _, mode := range []string{"run", "output", "combined", "start"} {
		t.Run(mode, func(t *testing.T) {
			cmd := helperCommand("echo-exit", "partial").CheckExit()
			var output string
			var err error
			switch mode {
			case "run":
				var result Result
				result, err = cmd.Run()
				output = result.Stdout
				if result.Err != err {
					t.Fatal(result, err)
				}
			case "output":
				output, err = cmd.Output()
			case "combined":
				output, err = cmd.CombinedOutput()
			case "start":
				child := cmd.Start()
				result, waitErr := child.Wait()
				err, output = waitErr, result.Stdout
				again, repeated := child.Wait()
				if repeated != err || again.Err != err || again.Stdout != output {
					t.Fatal("background result changed")
				}
			}
			var exit *ExitError
			if !errors.As(err, &exit) || exit.Result.ExitCode != 7 || exit.Result.Stdout != "partial" || output != "partial" {
				t.Fatal(output, err)
			}
		})
	}
	if result, err := helperCommand("echo", "success").CheckExit().Run(); err != nil || result.Stdout != "success" {
		t.Fatal(result, err)
	}
	failure := errors.New("input unavailable")
	result, err := helperCommand("input-exit", "7").StdinReader(&partialInput{err: failure}).CheckExit().Run()
	var exit *ExitError
	if !errors.Is(err, failure) || errors.As(err, &exit) || result.ExitCode != 7 {
		t.Fatal(result, err)
	}
}

// TestCheckedExitDecoding rejects failed child status before the decoder reads its output.
func TestCheckedExitDecoding(t *testing.T) {
	type Product struct {
		Name string `json:"name"`
	}
	for _, source := range []string{"stdout", "stderr", "combined"} {
		for _, checked := range []bool{false, true} {
			t.Run(source+"/"+strconv.FormatBool(checked), func(t *testing.T) {
				cmd := helperCommand("echo-exit", `{"name":"Coffee"}`)
				if source == "stderr" {
					cmd = helperCommand("stderr-exit", `{"name":"Coffee"}`)
				}
				if checked {
					cmd.CheckExit()
				}
				chain := cmd.DecodeJSON()
				if source == "stderr" {
					chain.FromStderr()
				}
				if source == "combined" {
					chain.FromCombined()
				}
				product, err := chain.As[Product]()
				var exit *ExitError
				if checked {
					if !errors.As(err, &exit) || exit.Result.ExitCode != 7 || product.Name != "" {
						t.Fatal(product, err)
					}
				} else if err != nil || product.Name != "Coffee" {
					t.Fatal(product, err)
				}
			})
		}
	}
	called := false
	decoder := DecoderFunc(func([]byte, any) error { called = true; return nil })
	var product Product
	err := helperCommand("echo-exit", "invalid JSON").CheckExit().Decode(decoder).Into(&product)
	var exit *ExitError
	if !errors.As(err, &exit) || called {
		t.Fatal("decoder ran before checked exit", err)
	}
	if err := helperCommand("echo", `{"name":"Coffee"}`).CheckExit().DecodeJSON().Into(&product); err != nil || product.Name != "Coffee" {
		t.Fatal(product, err)
	}
	_, err = helperCommand("echo-exit", "invalid JSON").CheckExit().DecodeJSON().As[Product]()
	var syntax *json.SyntaxError
	if !errors.As(err, &exit) || errors.As(err, &syntax) {
		t.Fatal(err)
	}
}

// TestCheckedExitPipelines checks the selected result while leaving per-stage status untouched.
func TestCheckedExitPipelines(t *testing.T) {
	for _, bestEffort := range []bool{false, true} {
		for _, perStage := range []bool{false, true} {
			first := helperCommand("echo-exit", "input")
			last := helperPipe(first, "cat").CheckExit()
			if bestEffort {
				last.PipeBestEffort()
			}
			var err error
			if perStage {
				var results []Result
				results, err = last.PipelineResults()
				if len(results) != 2 || results[0].ExitCode != 7 || results[0].Err != nil || results[1].ExitCode != 0 || results[1].Err != nil {
					t.Fatal(results)
				}
			} else {
				_, err = last.Run()
			}
			var exit *ExitError
			if bestEffort {
				if err != nil {
					t.Fatal(err)
				}
			} else if !errors.As(err, &exit) || exit.Result.ExitCode != 7 {
				t.Fatal(err)
			}
		}
	}
	cmd := helperPipe(helperCommand("echo", "input"), "echo-exit", "partial").PipeBestEffort().CheckExit()
	if _, err := cmd.Run(); err == nil {
		t.Fatal("failed last stage was accepted")
	}
	failure := errors.New("input unavailable")
	first := helperCommand("input-exit", "7").StdinReader(&partialInput{err: failure})
	last := helperPipe(first, "cat").PipeBestEffort().CheckExit()
	results, err := last.PipelineResults()
	var exit *ExitError
	if !errors.Is(err, failure) || errors.As(err, &exit) || results[1].ExitCode != 0 {
		t.Fatal(results, err)
	}
}
