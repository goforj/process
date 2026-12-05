package examples

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestPrograms verifies output from every generated program on Unix. Windows
// runs portable Go-command examples and compiles the remaining programs through
// go test ./..., since their external tools and signals are platform-specific.
func TestPrograms(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	portable := map[string]bool{"configuredimport": true, "runner.settings": true, "cancelableinput": true, "cmd.checkexit": true, "previewservice": true, "concurrentbuild": true, "newrunner": true, "runner.run": true, "runner.dir": true,
		"runner.timeout": true, "runner.waitdelay": true, "ensuresuccessful": true,
		"invocationerror.error": true, "invocationerror.unwrap": true, "observeoutput": true, "runner.observeoutput": true, "cmd.observeoutput": true, "chunks": true, "waitforoutput": true, "stop": true, "withsignal": true, "run": true, "start": true, "dir": true, "env": true, "unsetenv": true, "withoutinheritingenv": true, "timeout": true, "idletimeout": true, "waitdelay": true, "stdout": true, "stderr": true, "disablebuffering": true, "checkexit": true, "outputlimit": true, "cmd.outputlimit": true, "linelimit": true, "runner.outputlimit": true, "outputlimiterror.error": true, "runner.starter": true, "newgroup": true, "group.using": true, "group.failfast": true, "group.run": true, "withprocesstree": true, "runner.withprocesstree": true, "creationflags": true, "hidewindow": true, "exiterror.error": true,
		"timeouterror.error": true, "timeouterror.unwrap": true, "decoderfunc.decode": true}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(entry.Name(), "main.go")); os.IsNotExist(err) {
			continue
		}
		t.Run(entry.Name(), func(t *testing.T) {
			if runtime.GOOS == "windows" && !portable[entry.Name()] {
				t.Skip("requires Unix tools or signals; package compilation remains required")
			}
			want, err := os.ReadFile(filepath.Join(entry.Name(), "output.txt"))
			if err != nil {
				t.Fatalf("missing generated output expectation: %v", err)
			}
			binary := filepath.Join(t.TempDir(), "example")
			if runtime.GOOS == "windows" {
				binary += ".exe"
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			args := []string{"build", "-o", binary}
			if raceEnabled {
				args = append(args, "-race")
			}
			args = append(args, "./"+entry.Name())
			if output, err := exec.CommandContext(ctx, "go", args...).CombinedOutput(); err != nil {
				t.Fatalf("build: %v\n%s", err, output)
			}
			cmd := exec.CommandContext(ctx, binary)
			cmd.WaitDelay = time.Second
			var diagnostics bytes.Buffer
			cmd.Stderr = &diagnostics
			output, err := cmd.Output()
			if err != nil {
				t.Fatalf("run: %v\n%s", err, diagnostics.String())
			}
			got := normalizedOutput(string(output))
			expected := normalizedOutput(string(want))
			if got != expected {
				t.Fatalf("output = %q; want %q\nstderr:\n%s", got, expected, diagnostics.String())
			}
		})
	}
}

// normalizedOutput applies the same checkout-independent newline policy to both sides.
func normalizedOutput(text string) string {
	return strings.ReplaceAll(strings.TrimSpace(text), "\r\n", "\n")
}
