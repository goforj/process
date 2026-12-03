// Command examplegen keeps runnable examples synchronized with process GoDoc.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// main exits non-zero so watcher and CI invocations cannot silently accept stale generation.
func main() {
	if err := run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	fmt.Println("✔ Examples generated in ./examples/")
}

// run rebuilds every GoDoc-backed example against one consistent library snapshot.
func run() error {
	root, err := findRoot()
	if err != nil {
		return err
	}

	examplesDir := filepath.Join(root, "examples")
	if err := os.MkdirAll(examplesDir, 0o755); err != nil {
		return err
	}

	modPath, err := modulePath(root)
	if err != nil {
		return err
	}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, root, nil, parser.ParseComments)
	if err != nil {
		return err
	}

	pkgName, err := selectPackage(pkgs)
	if err != nil {
		return err
	}

	pkg, ok := pkgs[pkgName]
	if !ok {
		return fmt.Errorf(`package %q not found in %s`, pkgName, root)
	}

	funcs := map[string]*FuncDoc{}

	filenames := make([]string, 0, len(pkg.Files))
	for filename := range pkg.Files {
		filenames = append(filenames, filename)
	}
	sort.Strings(filenames)

	for _, filename := range filenames {
		file := pkg.Files[filename]
		if strings.Contains(filename, "_test.go") {
			continue
		}

		for name, fd := range extractFuncDocs(fset, filename, file) {
			if existing, ok := funcs[name]; ok {
				existing.Examples = append(existing.Examples, fd.Examples...)
			} else {
				funcs[name] = fd
			}
		}
	}

	for _, fd := range funcs {
		if len(fd.Examples) == 0 {
			return fmt.Errorf("public API %s has no executable example", fd.Name)
		}
		sort.Slice(fd.Examples, func(i, j int) bool {
			return fd.Examples[i].Line < fd.Examples[j].Line
		})

		if err := writeMain(examplesDir, fd, modPath); err != nil {
			return err
		}

		// Debug / inspection hook (optional)
		//env.Dump(fd)
	}

	return writeExpectedOutputs(examplesDir)
}

// findRoot skips nested module boundaries because generation always targets the parent library module.
func findRoot() (string, error) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}

	for candidate := workingDirectory; ; candidate = filepath.Dir(candidate) {
		if fileExists(filepath.Join(candidate, "go.mod")) && fileExists(filepath.Join(candidate, "process.go")) {
			return filepath.Clean(candidate), nil
		}
		parent := filepath.Dir(candidate)
		if parent == candidate {
			break
		}
	}

	return "", fmt.Errorf("could not find library module root")
}

// fileExists reports whether path is accessible while probing repository roots.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// modulePath reads the parent module path so generated imports never depend on a hard-coded checkout.
func modulePath(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module ")), nil
		}
	}

	return "", fmt.Errorf("module path not found in go.mod")
}

//
// ------------------------------------------------------------
// Data models
// ------------------------------------------------------------
//

// FuncDoc captures the metadata needed to render one documented function.
type FuncDoc struct {
	Name        string
	Group       string
	Description string
	Examples    []Example
}

// Example captures an executable snippet and its source location.
type Example struct {
	FuncName string
	File     string
	Label    string
	Line     int
	Code     string
}

//
// ------------------------------------------------------------
// Example extraction
// ------------------------------------------------------------
//

var exampleHeader = regexp.MustCompile(`(?i)^\s*Example:\s*(.*)$`)
var groupHeader = regexp.MustCompile(`(?i)^\s*@group\s+(.+)$`)

type docLine struct {
	text string
	pos  token.Pos
}

// extractFuncDocs merges platform-specific declarations because one API may have several build-tagged implementations.
func extractFuncDocs(
	fset *token.FileSet,
	filename string,
	file *ast.File,
) map[string]*FuncDoc {

	out := map[string]*FuncDoc{}

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Doc == nil {
			continue
		}

		name := documentedName(fn)
		if !ast.IsExported(fn.Name.Name) || !hasExportedReceiver(fn) {
			continue
		}

		fd := &FuncDoc{
			Name:        name,
			Group:       extractGroup(fn.Doc),
			Description: extractFuncDescription(fn.Doc),
			Examples:    extractBlocks(fset, filename, name, fn),
		}
		if existing, ok := out[name]; ok {
			existing.Examples = append(existing.Examples, fd.Examples...)
		} else {
			out[name] = fd
		}
	}

	return out
}

// documentedName distinguishes reusable runner methods from existing command methods.
func documentedName(fn *ast.FuncDecl) string {
	if fn.Doc != nil {
		for _, line := range strings.Split(fn.Doc.Text(), "\n") {
			if name, ok := strings.CutPrefix(strings.TrimSpace(line), "@name "); ok {
				return strings.TrimSpace(name)
			}
		}
	}
	if fn.Recv != nil {
		receiver := fn.Recv.List[0].Type
		if pointer, ok := receiver.(*ast.StarExpr); ok {
			receiver = pointer.X
		}
		if name, ok := receiver.(*ast.Ident); ok {
			switch name.Name {
			case "Runner", "Group", "OutputLimitError", "ExitError", "TimeoutError", "DecoderFunc":
				return name.Name + "." + fn.Name.Name
			}
		}
	}
	return fn.Name.Name
}

// hasExportedReceiver excludes methods whose unexported receiver makes them package-internal.
func hasExportedReceiver(fn *ast.FuncDecl) bool {
	if fn.Recv == nil {
		return true
	}
	typeExpr := fn.Recv.List[0].Type
	if pointer, ok := typeExpr.(*ast.StarExpr); ok {
		typeExpr = pointer.X
	}
	identifier, ok := typeExpr.(*ast.Ident)
	return ok && ast.IsExported(identifier.Name)
}

// extractGroup keeps the generated index aligned with the source-level grouping annotation.
func extractGroup(group *ast.CommentGroup) string {
	lines := docLines(group)

	for _, dl := range lines {
		trimmed := strings.TrimSpace(dl.text)
		if m := groupHeader.FindStringSubmatch(trimmed); m != nil {
			return strings.TrimSpace(m[1])
		}
	}

	return "Other"
}

// extractFuncDescription keeps explanatory prose regardless of where generator annotations appear.
func extractFuncDescription(group *ast.CommentGroup) string {
	lines := docLines(group)
	var desc []string

	for _, dl := range lines {
		trimmed := strings.TrimSpace(dl.text)

		if exampleHeader.MatchString(trimmed) {
			break
		}
		if strings.HasPrefix(trimmed, "@") {
			continue
		}

		if len(desc) == 0 && trimmed == "" {
			continue
		}

		desc = append(desc, dl.text)
	}

	for len(desc) > 0 && strings.TrimSpace(desc[len(desc)-1]) == "" {
		desc = desc[:len(desc)-1]
	}

	return strings.Join(desc, "\n")
}

// docLines retains source positions so examples can be rendered in declaration order.
func docLines(group *ast.CommentGroup) []docLine {
	var lines []docLine

	for _, c := range group.List {
		text := c.Text

		if strings.HasPrefix(text, "//") {
			line := strings.TrimPrefix(text, "//")
			if strings.HasPrefix(line, " ") {
				line = line[1:]
			}
			if strings.HasPrefix(line, "\t") {
				line = line[1:]
			}
			lines = append(lines, docLine{
				text: line,
				pos:  c.Slash,
			})
		}
	}

	return lines
}

// extractBlocks preserves each labeled example as an independently ordered source fragment.
func extractBlocks(
	fset *token.FileSet,
	filename, funcName string,
	fn *ast.FuncDecl,
) []Example {

	var out []Example
	lines := docLines(fn.Doc)

	var label string
	var collected []string
	var startLine int
	inExample := false

	flush := func() {
		if len(collected) == 0 {
			return
		}

		out = append(out, Example{
			FuncName: funcName,
			File:     filename,
			Label:    label,
			Line:     startLine,
			Code:     strings.Join(collected, "\n"),
		})

		collected = nil
		label = ""
		inExample = false
	}

	for _, dl := range lines {
		raw := dl.text
		trimmed := strings.TrimSpace(raw)

		if m := exampleHeader.FindStringSubmatch(trimmed); m != nil {
			flush()
			inExample = true
			label = strings.TrimSpace(m[1])
			startLine = fset.Position(dl.pos).Line
			continue
		}

		if !inExample {
			continue
		}

		collected = append(collected, raw)
	}

	flush()
	return out
}

// selectPackage picks the primary package to document.
// Strategy:
//  1. If only one package exists, use it.
//  2. Prefer the non-"main" package with the most files.
//  3. Fall back to the first package alphabetically.
func selectPackage(pkgs map[string]*ast.Package) (string, error) {
	if len(pkgs) == 0 {
		return "", fmt.Errorf("no packages found")
	}

	if len(pkgs) == 1 {
		for name := range pkgs {
			return name, nil
		}
	}

	type candidate struct {
		name  string
		count int
	}

	candidates := make([]candidate, 0, len(pkgs))
	for name, pkg := range pkgs {
		candidates = append(candidates, candidate{
			name:  name,
			count: len(pkg.Files),
		})
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].count == candidates[j].count {
			return candidates[i].name < candidates[j].name
		}
		return candidates[i].count > candidates[j].count
	})

	for _, cand := range candidates {
		if cand.name != "main" {
			return cand.name, nil
		}
	}

	return candidates[0].name, nil
}

//
// ------------------------------------------------------------
// Write ./examples/<func>/main.go
// ------------------------------------------------------------
//

// writeMain emits one directly runnable command inside the nested examples module.
func writeMain(base string, fd *FuncDoc, importPath string) error {
	if len(fd.Examples) == 0 {
		return nil
	}

	if importPath == "" {
		return fmt.Errorf("import path cannot be empty")
	}

	for _, example := range fd.Examples {
		_, ok := exampleOutput(example.Code)
		if !ok {
			return fmt.Errorf("%s example %q has no Output comment", fd.Name, example.Label)
		}
	}
	dir := filepath.Join(base, strings.ToLower(fd.Name))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	var buf bytes.Buffer

	buf.WriteString("package main\n\n")

	imports := map[string]bool{
		importPath: true,
		"fmt":      true,
		"os":       true,
	}

	for _, ex := range fd.Examples {
		if strings.Contains(ex.Code, "errors.") {
			imports["errors"] = true
		}
		if strings.Contains(ex.Code, "io.") {
			imports["io"] = true
		}
		if strings.Contains(ex.Code, "fmt.") {
			imports["fmt"] = true
		}
		if strings.Contains(ex.Code, "json.") {
			imports["encoding/json"] = true
		}
		if strings.Contains(ex.Code, "strings.") {
			imports["strings"] = true
		}
		if strings.Contains(ex.Code, "os.") {
			imports["os"] = true
		}
		if strings.Contains(ex.Code, "exec.") {
			imports["os/exec"] = true
		}
		if strings.Contains(ex.Code, "context.") {
			imports["context"] = true
		}
		if strings.Contains(ex.Code, "regexp.") {
			imports["regexp"] = true
		}
		if strings.Contains(ex.Code, "syscall.") {
			imports["syscall"] = true
		}
		if strings.Contains(ex.Code, "redis.") {
			imports["github.com/redis/go-redis/v9"] = true
		}
		if strings.Contains(ex.Code, "time.") {
			imports["time"] = true
		}
		if strings.Contains(ex.Code, "gocron") {
			imports["github.com/go-co-op/gocron/v2"] = true
		}
		if strings.Contains(ex.Code, "scheduler") {
			imports["github.com/goforj/scheduler"] = true
		}
		if strings.Contains(ex.Code, "filepath.") {
			imports["path/filepath"] = true
		}
		if strings.Contains(ex.Code, "godump.") {
			imports["github.com/goforj/godump"] = true
		}
		if strings.Contains(ex.Code, "rand.") {
			imports["crypto/rand"] = true
		}
		if strings.Contains(ex.Code, "base64.") {
			imports["encoding/base64"] = true
		}
	}

	if len(imports) == 1 {
		buf.WriteString("import ")
		for imp := range imports {
			buf.WriteString(fmt.Sprintf("%q", imp))
		}
		buf.WriteString("\n\n")
	} else {
		buf.WriteString("import (\n")
		keys := make([]string, 0, len(imports))
		for k := range imports {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			leftStandard, rightStandard := !strings.Contains(keys[i], "."), !strings.Contains(keys[j], ".")
			if leftStandard != rightStandard {
				return leftStandard
			}
			return keys[i] < keys[j]
		})
		for index, imp := range keys {
			if index > 0 && strings.Contains(imp, ".") != strings.Contains(keys[index-1], ".") {
				buf.WriteString("\n")
			}
			buf.WriteString("\t\"" + imp + "\"\n")
		}
		buf.WriteString(")\n\n")
	}

	buf.WriteString("// main reports failures after the workflow has released its resources.\n")
	buf.WriteString("func main() {\n if err := run(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }\n}\n\n")
	buf.WriteString("// run keeps deferred cleanup effective before main chooses an exit status.\n")
	buf.WriteString("func run() error {\n")

	if fd.Description != "" {
		for _, line := range strings.Split(fd.Description, "\n") {
			if strings.TrimSpace(line) == "" {
				buf.WriteString("\t//\n")
				continue
			}
			buf.WriteString("\t// " + line + "\n")
		}
		buf.WriteString("\n")
	}

	for _, ex := range fd.Examples {
		if ex.Label != "" {
			buf.WriteString("\t// Example: " + ex.Label + "\n")
		}

		ex.Code = strings.TrimLeft(ex.Code, "\n")

		for _, line := range strings.Split(ex.Code, "\n") {
			if strings.TrimSpace(line) == "" {
				buf.WriteString("\n")
			} else {
				buf.WriteString("\t" + line + "\n")
			}
		}
	}

	buf.WriteString("return nil\n}\n")

	source, err := format.Source(buf.Bytes())
	if err != nil {
		return fmt.Errorf("format %s example: %w", fd.Name, err)
	}

	return os.WriteFile(filepath.Join(dir, "main.go"), source, 0o644)
}

// exampleOutput reads standard Go Output comments without treating explanatory
// comments elsewhere in the snippet as expected output.
func exampleOutput(code string) (string, bool) {
	var output strings.Builder
	found, collecting := false, false
	for _, line := range strings.Split(code, "\n") {
		line = strings.TrimSpace(line)
		if line == "// Output:" {
			found, collecting = true, true
			continue
		}
		if collecting {
			if !strings.HasPrefix(line, "//") {
				collecting = false
				continue
			}
			output.WriteString(strings.TrimPrefix(strings.TrimPrefix(line, "//"), " "))
			output.WriteByte('\n')
		}
	}
	return output.String(), found
}

// writeExpectedOutputs keeps manually maintained programs and generated
// programs under the same output contract without another handwritten fixture.
func writeExpectedOutputs(directory string) error {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(directory, entry.Name(), "main.go")
		source, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		output, ok := exampleOutput(string(source))
		if !ok {
			return fmt.Errorf("%s has no Output comment", path)
		}
		if err := os.WriteFile(filepath.Join(directory, entry.Name(), "output.txt"), []byte(output), 0o644); err != nil {
			return err
		}
	}
	return nil
}
