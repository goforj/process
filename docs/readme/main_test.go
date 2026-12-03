package main

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// TestHasExportedReceiver verifies that generated API docs exclude internal helper methods.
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

// TestCountTestOutput separates dependency diagnostics from executed test events.
func TestCountTestOutput(t *testing.T) {
	stdout := []byte(`{"Action":"run","Test":"TestOne"}
{"Action":"run","Test":"TestOne/subtest"}
{"Action":"pass","Test":"TestOne"}
{"Action":"run"}
`)
	got, err := countTestOutput(stdout, []byte("go: downloading dependency"), nil)
	if err != nil || got != 2 {
		t.Fatalf("countTestOutput() = %d, %v; want 2, nil", got, err)
	}
}

// TestCountTestOutputErrors preserves diagnostics without accepting partial evidence.
func TestCountTestOutputErrors(t *testing.T) {
	for _, failure := range []struct {
		name   string
		stdout string
		err    error
	}{
		{"command", "", errors.New("command failed")},
		{"malformed", `{"Action":"run","Test":"TestOne"}` + "\nnot-json", nil},
	} {
		t.Run(failure.name, func(t *testing.T) {
			got, err := countTestOutput([]byte(failure.stdout), []byte("dependency diagnostic"), failure.err)
			if err == nil || got != 0 || !strings.Contains(err.Error(), "dependency diagnostic") {
				t.Fatalf("countTestOutput() = %d, %v; want diagnostic error", got, err)
			}
		})
	}
}

// TestUpdateTestsSectionKeepsCanonicalPlatform prevents local totals from replacing CI evidence.
func TestUpdateTestsSectionKeepsCanonicalPlatform(t *testing.T) {
	original := "header\n" + testCountStart + "\nold badge\n" + testCountEnd + "\nbody"
	for _, goos := range []string{"linux", "darwin", "windows"} {
		t.Run(goos, func(t *testing.T) {
			got, err := updateTestsSection(original, 42, goos)
			if err != nil {
				t.Fatal(err)
			}
			if goos != "linux" {
				if got != original {
					t.Fatal("non-Linux generation replaced canonical evidence")
				}
				return
			}
			if !strings.Contains(got, "tests-42-brightgreen") || !strings.HasPrefix(got, "header\n"+testCountStart) || !strings.HasSuffix(got, testCountEnd+"\nbody") {
				t.Fatalf("canonical badge changed unrelated content: %s", got)
			}
		})
	}
}

// TestUpdateTestsSectionRejectsMalformedMarkers prevents silent evidence loss on every platform.
func TestUpdateTestsSectionRejectsMalformedMarkers(t *testing.T) {
	for _, goos := range []string{"linux", "darwin"} {
		for _, source := range []string{"", testCountStart, testCountEnd, testCountEnd + testCountStart} {
			if _, err := updateTestsSection(source, 42, goos); err == nil {
				t.Fatalf("accepted malformed markers on %s: %q", goos, source)
			}
		}
	}
}

// TestRenderAPIKeepsExamples checks navigation against the real documented library surface.
func TestRenderAPIKeepsExamples(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	funcs, err := parseFuncs(root)
	if err != nil {
		t.Fatal(err)
	}
	output, err := renderAPI(funcs)
	if err != nil {
		t.Fatal(err)
	}
	index, _, found := strings.Cut(output, "\n## Arguments\n")
	if !found {
		t.Fatal("API examples are missing")
	}
	if !strings.Contains(index, "[Command](#command)") || !strings.Contains(index, "[DisableBuffering](#disablebuffering)") || strings.Contains(index, "[Unwrap](#unwrap)") {
		t.Fatal("index lost common operations or included error plumbing")
	}
	for _, expected := range []string{
		`<a id="unwrap"></a>Unwrap`,
		`<a id="context-&amp;-cancellation"></a>`,
		`<a id="environment-&amp;-i/o-control"></a>`,
		`<a id="pipelining-1"></a>`,
		`<a id="pipelining-2"></a>`,
		`<a id="disablebuffering"></a>DisableBuffering`,
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("missing example or legacy anchor: %s", expected)
		}
	}
}

// TestPrimaryIndexRejectsStaleMetadata keeps source changes from silently breaking navigation.
func TestPrimaryIndexRejectsStaleMetadata(t *testing.T) {
	for _, scenario := range []struct {
		name string
		fn   *FuncDoc
		want string
	}{
		{"missing API", nil, "Command is missing"},
		{"wrong category", &FuncDoc{Name: "Command", Group: "Other"}, "belongs to Other"},
		{"missing example", &FuncDoc{Name: "Command", Group: "Construction"}, "has no example"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var funcs []*FuncDoc
			if scenario.fn != nil {
				funcs = append(funcs, scenario.fn)
			}
			if _, err := primaryIndex(funcs); err == nil || !strings.Contains(err.Error(), scenario.want) {
				t.Fatalf("expected %q, got %v", scenario.want, err)
			}
			if _, err := renderAPI(funcs); err == nil {
				t.Fatal("rendering accepted stale index metadata")
			}
		})
	}
}

// TestRunnerMethodIdentity prevents new runner methods from replacing command examples.
func TestRunnerMethodIdentity(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "surface.go", `
package surface
type Runner struct{}
type Cmd struct{}
func NewRunner() {}
func (Runner) Run() {}
func (*Runner) Start() {}
func (*Cmd) Run() {}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			got = append(got, documentedName(fn))
		}
	}
	if strings.Join(got, ",") != "NewRunner,Runner.Run,Runner.Start,Run" {
		t.Fatal(got)
	}
}
