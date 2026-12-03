package process

import (
	"bytes"
	"strings"
	"testing"
)

// TestDisableBufferingRetainsStreaming checks every stdout and stderr destination without result capture.
func TestDisableBufferingRetainsStreaming(t *testing.T) {
	for _, mode := range []string{"discard", "writers", "callbacks", "writers and callbacks", "combined"} {
		t.Run(mode, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var outLines, errLines []string
			cmd := helperCommand("mix").DisableBuffering()
			if strings.Contains(mode, "writers") || mode == "combined" {
				cmd.StdoutWriter(&stdout).StderrWriter(&stderr)
			}
			if strings.Contains(mode, "callbacks") {
				cmd.OnStdout(func(line string) { outLines = append(outLines, line) }).OnStderr(func(line string) { errLines = append(errLines, line) })
			}
			if mode == "combined" {
				combined, err := cmd.CombinedOutput()
				if err != nil || combined != "" {
					t.Fatalf("combined capture: %q, %v", combined, err)
				}
			} else {
				result, err := cmd.Run()
				if err != nil || !result.OK() || result.Stdout != "" || result.Stderr != "" {
					t.Fatalf("disabled capture: %#v, %v", result, err)
				}
			}
			if strings.Contains(mode, "writers") || mode == "combined" {
				if stdout.String() != "ac" || stderr.String() != "b" {
					t.Fatalf("writers received %q and %q", stdout.String(), stderr.String())
				}
			}
			if strings.Contains(mode, "callbacks") && (strings.Join(outLines, "") != "ac" || strings.Join(errLines, "") != "b") {
				t.Fatalf("callbacks received %v and %v", outLines, errLines)
			}
		})
	}
}

// TestDisableBufferingPreservesPipelineAndStatus keeps data flow and exit reporting independent of capture.
func TestDisableBufferingPreservesPipelineAndStatus(t *testing.T) {
	var streamed bytes.Buffer
	results, err := helperPipe(helperCommand("echo", "pipeline").DisableBuffering().StdoutWriter(&streamed), "cat").PipelineResults()
	if err != nil || len(results) != 2 || results[0].Stdout != "" || results[1].Stdout != "pipeline" || streamed.String() != "pipeline" {
		t.Fatalf("pipeline results: %#v, %v, streamed %q", results, err, streamed.String())
	}
	result, err := helperCommand("exit", "7").DisableBuffering().Run()
	if err != nil || result.ExitCode != 7 || result.OK() {
		t.Fatalf("exit status: %#v, %v", result, err)
	}
}

// TestDisableBufferingPTYWriters exercises merged terminal routing without an OS-specific fixture.
func TestDisableBufferingPTYWriters(t *testing.T) {
	for _, mode := range []string{"discard", "stdout", "stderr", "shared", "separate", "callbacks"} {
		t.Run(mode, func(t *testing.T) {
			var captured, combined, stdout, stderr bytes.Buffer
			cmd := Command("unused").DisableBuffering()
			var lines []string
			switch mode {
			case "stdout":
				cmd.StdoutWriter(&stdout)
			case "stderr":
				cmd.StderrWriter(&stderr)
			case "shared":
				cmd.StdoutWriter(&stdout).StderrWriter(&stdout)
			case "separate":
				cmd.StdoutWriter(&stdout).StderrWriter(&stderr)
			case "callbacks":
				cmd.OnStdout(func(line string) { lines = append(lines, line) })
			}
			writer, flush := cmd.ptyWriterWithFlush(&captured, true, &combined, nil)
			if _, err := writer.Write([]byte("terminal")); err != nil {
				t.Fatal(err)
			}
			if flush != nil {
				flush()
			}
			if captured.Len() != 0 || combined.Len() != 0 {
				t.Fatal("PTY retained disabled capture")
			}
			if (mode == "stdout" || mode == "shared" || mode == "separate") && stdout.String() != "terminal" {
				t.Fatalf("stdout: %q", stdout.String())
			}
			if (mode == "stderr" || mode == "separate") && stderr.String() != "terminal" {
				t.Fatalf("stderr: %q", stderr.String())
			}
			if mode == "callbacks" && strings.Join(lines, "") != "terminal" {
				t.Fatalf("callbacks: %v", lines)
			}
		})
	}
}
