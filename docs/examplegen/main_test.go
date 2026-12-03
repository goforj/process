package main

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestHasExportedReceiver verifies that example generation follows the public API boundary.
func TestHasExportedReceiver(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "surface.go", `
package surface
type Public struct{}
type private struct{}
func Top() {}
func (*Public) Method() {}
func (*private) Hidden() {}
`, 0)
	if err != nil {
		t.Fatalf("parse declarations: %v", err)
	}

	got := map[string]bool{}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			got[fn.Name.Name] = hasExportedReceiver(fn)
		}
	}
	if !got["Top"] || !got["Method"] || got["Hidden"] {
		t.Fatalf("unexpected receiver visibility: %v", got)
	}
}

// TestRunnerMethodIdentity prevents generated programs from overwriting command examples.
func TestRunnerMethodIdentity(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "surface.go", `
package surface
type Runner struct{}
type Cmd struct{}
// Run executes a reusable runner.
func (Runner) Run() {}
// Start executes asynchronously.
func (*Runner) Start() {}
// Run executes a configured command.
func (*Cmd) Run() {}
// hidden must stay internal.
func (Runner) hidden() {}
`, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	docs := extractFuncDocs(fset, "surface.go", file)
	if len(docs) != 3 || docs["Run"].Description != "Run executes a configured command." || docs["Runner.Run"].Description != "Run executes a reusable runner." || docs["Runner.Start"] == nil {
		t.Fatal(docs)
	}
}

// TestExampleOutputIgnoresExplanations verifies standard output markers and multiple examples.
func TestExampleOutputIgnoresExplanations(t *testing.T) {
	got, ok := exampleOutput("// Explain input.\nfmt.Println(1)\n// Output:\n// 1\n\nfmt.Println(2)\n// Output:\n// 2")
	if !ok || got != "1\n2\n" {
		t.Fatal(got, ok)
	}
	if _, ok := exampleOutput("// No output marker."); ok {
		t.Fatal("accepted missing output")
	}
}

// TestRepeatedMethodNamesKeepExamples verifies a helper method cannot erase a command example.
func TestRepeatedMethodNamesKeepExamples(t *testing.T) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "api.go", `package surface
// Decode configures the command.
// Example: custom decoder
//
// fmt.Println("decoded")
// // Output:
// // decoded
func (*Cmd) Decode() {}
// Decode implements the decoder interface.
func (DecoderFunc) Decode() {}
`, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	docs := extractFuncDocs(set, "api.go", file)
	if len(docs["Decode"].Examples) != 1 {
		t.Fatal("helper method erased the command example")
	}
}

// TestGeneratedFailurePreservesCleanup verifies error reporting, exit status,
// and deferred resource cleanup through the generated executable itself.
func TestGeneratedFailurePreservesCleanup(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	marker := filepath.Join(directory, "cleanup-marker")
	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(directory, "not-installed")
	doc := &FuncDoc{Name: "failure", Examples: []Example{{Code: fmt.Sprintf("defer os.Remove(%q)\nif _, err := process.Command(%q).Run(); err != nil { return err }\n// Output:\n", marker, missing)}}}
	if err := writeMain(directory, doc, "github.com/goforj/process"); err != nil {
		t.Fatal(err)
	}
	mod := fmt.Sprintf("module example.test/generated\n\ngo 1.27.0\n\nrequire github.com/goforj/process v0.1.0\nreplace github.com/goforj/process => %q\n", filepath.ToSlash(root))
	if err := os.WriteFile(filepath.Join(directory, "go.mod"), []byte(mod), 0o600); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(directory, "example")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	build := exec.CommandContext(ctx, "go", "build", "-mod=mod", "-o", binary, "./failure")
	build.Dir = directory
	build.Env = append(os.Environ(), "GOWORK=off")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	output, err := exec.CommandContext(ctx, binary).CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(string(output), "not-installed") || strings.Contains(string(output), "panic:") {
		t.Fatalf("failure = %v, output %q", err, output)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("deferred cleanup did not run: %v", err)
	}
}

// TestDocumentedNamesKeepFacadeAndMethodsDistinct protects generated programs from symbol collisions.
func TestDocumentedNamesKeepFacadeAndMethodsDistinct(t *testing.T) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "identity.go", `package example
// Run executes a default command.
func Run() {}
// Run executes a configured command.
// @name Cmd.Run
func (*Cmd) Run() {}
// Run executes a group.
func (Group) Run() {}
`, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			names[documentedName(fn)] = true
		}
	}
	if len(names) != 3 || !names["Run"] || !names["Cmd.Run"] || !names["Group.Run"] {
		t.Fatal(names)
	}
}
