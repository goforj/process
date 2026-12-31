<p align="center">
  <img src="https://raw.githubusercontent.com/goforj/process/main/docs/images/logo-process.png" width="300" alt="process logo">
</p>

<p align="center">
    Run commands, stream output, and manage subprocesses in Go.
</p>

<p align="center">
    <a href="https://pkg.go.dev/goforj.dev/process"><img src="https://pkg.go.dev/badge/goforj.dev/process.svg" alt="Go Reference"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT"></a>
    <a href="https://github.com/goforj/process/actions"><img src="https://github.com/goforj/process/actions/workflows/test.yml/badge.svg" alt="Go Test"></a>
    <a href="https://go.dev"><img src="https://img.shields.io/badge/go-1.27+-blue?logo=go" alt="Go version"></a>
    <!-- goforj:release-badges:start -->
<img src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgoforj%2Fprocess%2Frelease-badges%2Frelease.json&amp;query=%24.display&amp;label=version&amp;color=blue" alt="Version">
  <a href="https://github.com/goforj/process/releases"><img src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgoforj%2Fprocess%2Frelease-badges%2Frelease.json&amp;query=%24.count&amp;label=releases&amp;color=blue" alt="Published GitHub release count"></a>
<!-- goforj:release-badges:end -->
    <a href="https://codecov.io/gh/goforj/process"><img src="https://codecov.io/github/goforj/process/graph/badge.svg" alt="Unit coverage"></a>
<!-- test-count:embed:start -->
    <img src="https://img.shields.io/badge/tests-508-brightgreen" alt="Tests (Linux CI)">
<!-- test-count:embed:end -->

</p>

<!-- goforj:navigation:start -->
<p align="center">
  <a href="#quick-start">Quick Start</a> ·
  <a href="#stream-json-records">JSON streams</a> ·
  <a href="#runnable-examples">Examples</a> ·
  <a href="https://github.com/goforj/process/blob/main/docs/behavior.md">Behavior</a> ·
  <a href="#api-index">API</a>
</p>
<!-- goforj:navigation:end -->

## Installation

Requires Go 1.27 or newer. Install Process in your Go module:

```sh
go get goforj.dev/process
```

## Quick Start

<a id="basic-usage"></a>

Save this program as `main.go` in the same module, then run `go run .`:

```go
package main

import (
	"context"
	"fmt"
	"log"

	"goforj.dev/process"
)

// main prints the installed Go version.
func main() {
	result, err := process.Run(context.Background(), "go", "version")
	if err != nil {
		log.Fatal(err)
	}

	// A command's exit status is separate from an execution error.
	if !result.OK() {
		log.Fatalf("go exited with status %d: %s", result.ExitCode, result.Stderr)
	}
	fmt.Print(result.Stdout)
}
```

<a id="how-it-works"></a>
<a id="what-process-is"></a>
<a id="error-handling-model"></a>
<a id="compatibility-notes"></a>
<a id="non-goals-and-design-principles"></a>

Chain settings with `process.Timeout(...).Run(ctx, ...)`, or keep a [Runner](#newrunner) for repeated commands. See [execution and logging behavior](docs/behavior.md) for execution details, or use the [production guide](docs/production.md) for bounded commands, readiness, shutdown, and application tests.

## Stream JSON records

`go list -json` writes a separate JSON object for each package. Use [StreamJSON](#streamjson) to read each package as it arrives. Declare just the fields you need.

Replace `main` in the quick start with this function and run `go run .` again.

```go
// main prints each package path as Go reports it.
func main() {
	type Package struct{ ImportPath string }

	cmd := process.Command("go", "list", "-json", "fmt", "strings")
	for pkg, err := range cmd.StreamJSON[Package](context.Background()) {
		if err != nil {
			log.Print(err)
			return
		}
		fmt.Println(pkg.ImportPath)
		// fmt
		// strings
	}
}
```

The command starts when iteration begins. Running the loop again starts a new command. Use `break` to cancel the remaining work and wait for the process to exit. Check `err` on every iteration. A command can produce valid records and then exit with a nonzero status.

A JSON array counts as one value. For a command that prints a single array, use [DecodeJSON](#decodejson) with `.As[[]Package]()`. The [two-record example](examples/streamjson/main.go) shows how to read a stream from another command.

## Runnable Examples

<a id="kitchen-sink-chaining-example"></a>

Browse complete programs for [JSON decoding](examples/decodejson/main.go), [streaming output](examples/disablebuffering/main.go), [background execution](examples/done/main.go), and [pipelines](examples/kitchensink/main.go).

The [testing example](#processtest.fake) shows dependency injection and recorded commands. The [configured import](examples/configuredimport/main.go) and its [application test](examples/configuredimport/main_test.go) show how to pass `fake.Executor` and inspect the settings recorded for a call.

For service lifecycle and concurrency, use the [preview service](examples/previewservice/main.go) or [concurrent build](examples/concurrentbuild/main.go). Both include application tests.

<!-- api:embed:start -->

## API Index

| Group | Functions |
|------:|:-----------|
| **Execution** | [Run](#run) · [Start](#start) · [OutputTrimmed](#outputtrimmed) |
| **Runner** | [NewRunner](#newrunner) · [Runner.Run](#runner.run) · [Runner.Starter](#runner.starter) |
| **Context** | [Timeout](#timeout) · [IdleTimeout](#idletimeout) · [WaitDelay](#waitdelay) · [WithContext](#withcontext) |
| **Working Directory** | [Dir](#dir) |
| **Environment** | [Env](#env) · [UnsetEnv](#unsetenv) · [WithoutInheritingEnv](#withoutinheritingenv) |
| **Input** | [Input](#input) · [StdinString](#stdinstring) |
| **Output** | [DisableBuffering](#disablebuffering) · [OutputLimit](#outputlimit) · [LineLimit](#linelimit) |
| **Streaming** | [Stdout](#stdout) · [Stderr](#stderr) · [ObserveOutput](#observeoutput) · [Chunks](#chunks) · [WaitForOutput](#waitforoutput) |
| **Process** | [Done](#done) · [Wait](#wait) · [Stop](#stop) · [PID](#pid) |
| **Results** | [CheckExit](#checkexit) · [Cmd.CheckExit](#cmd.checkexit) · [OK](#ok) · [IsExitCode](#isexitcode) · [EnsureSuccessful](#ensuresuccessful) |
| **Testing** | [processtest.Fake](#processtest.fake) · [Runner.Settings](#runner.settings) · [processtest.Fake.Respond](#processtest.fake.respond) · [processtest.Fake.RespondFunc](#processtest.fake.respondfunc) · [processtest.Fake.AssertRan](#processtest.fake.assertran) · [processtest.Fake.Executor](#processtest.fake.executor) · [processtest.Fake.Start](#processtest.fake.start) · [processtest.Child.WaitForOutput](#processtest.child.waitforoutput) |
| **Groups** | [NewGroup](#newgroup) · [Group.Using](#group.using) · [Group.FailFast](#group.failfast) · [Group.Run](#group.run) |
| **Construction** | [Command](#command) |
| **Decoding** | [DecodeJSON](#decodejson) · [StreamJSON](#streamjson) · [DecodeYAML](#decodeyaml) · [As](#as) · [Into](#into) |
| **Pipelining** | [Pipe](#pipe) · [PipelineResults](#pipelineresults) |
| **OS Controls** | [WithProcessTree](#withprocesstree) |
| **Shadow Print** | [ShadowPrint](#shadowprint) · [WithMask](#withmask) |

See the [complete API documentation](https://pkg.go.dev/goforj.dev/process) for every exported type and method.

## Execution

### <a id="run"></a>Run

Run executes a command with default settings and the caller's context.
Arguments go directly to the executable. A nonzero exit remains result data.

```go
result, err := process.Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

<a id="advanced-features"></a>

### <a id="start"></a>Start

Start starts a command with default settings and reports startup failures immediately.

```go
child, err := process.Start(context.Background(), "go", "version")
if err != nil {
	return err
}
result, err := child.Wait()
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

<a id="output-handling"></a>

### <a id="outputtrimmed"></a>OutputTrimmed

OutputTrimmed executes the command and returns trimmed stdout and any error.

```go
out, err := process.Command("printf", "hello\n").OutputTrimmed()
if err != nil {
	return err
}
fmt.Println(out)
// hello
```

### <a id="cmd.run"></a>Cmd.Run

Run executes the command and returns the result and any execution error. A
non-zero exit code is represented in Result and does not itself produce an error.

```go
res, err := process.Command("go", "env", "GOOS").Run()
if err != nil {
	return err
}
fmt.Println(res.ExitCode == 0)
// true
```

### <a id="cmd.start"></a>Cmd.Start

Start executes the command asynchronously. Startup still completes synchronously,
so a returned Process represents either a fully started pipeline or a completed error.

```go
proc := process.Command("go", "env", "GOOS").Start()
res, err := proc.Wait()
if err != nil {
	return err
}
fmt.Println(res.ExitCode == 0)
// true
```

### <a id="combinedoutput"></a>CombinedOutput

CombinedOutput executes the command and returns stdout and stderr in observed
chunk order plus any execution error. Exact byte interleaving between the two
operating-system streams is inherently scheduler-dependent.

```go
output, err := process.Command("sh", "-c", "printf warning >&2").CombinedOutput()
if err != nil {
	return err
}
fmt.Println(output)
// warning
```

### <a id="onexeccmd"></a>OnExecCmd

OnExecCmd registers a callback to mutate the underlying exec.Cmd before process
attaches its stdin, output capture, and pipeline wiring. Use it for fields such
as SysProcAttr; process owns Stdin, Stdout, and Stderr during execution.

```go
result, err := process.Command("go", "version").OnExecCmd(func(cmd *exec.Cmd) {
	cmd.WaitDelay = time.Second
}).Run()
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="output"></a>Output

Output executes the command and returns stdout and any error.

```go
out, err := process.Command("printf", "hello").Output()
if err != nil {
	return err
}
fmt.Print(out)
// hello
```

### <a id="outputbytes"></a>OutputBytes

OutputBytes executes the command and returns stdout bytes and any error.

```go
out, err := process.Command("printf", "hello").OutputBytes()
if err != nil {
	return err
}
fmt.Println(string(out))
// hello
```

## Runner

### <a id="newrunner"></a>NewRunner

NewRunner returns reusable settings without starting a process.

```go
runner := process.NewRunner().Env("GOTOOLCHAIN", "local").Timeout(5 * time.Second).CheckExit()
result, err := runner.Run(context.Background(), "go", "env", "GOTOOLCHAIN")
if err != nil {
	return err
}
fmt.Print(result.Stdout)
// local
```

### <a id="runner.run"></a>Runner.Run

Run executes a fresh command using these settings. Arguments are passed
directly to the executable. A nil context is treated as context.Background.

```go
runner := process.NewRunner().Env("GOTOOLCHAIN", "local")
result, err := runner.Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="runner.starter"></a>Runner.Starter

Starter adapts these settings to the consumer-facing background contract.
Runner.Start keeps returning *Process for callers that need native controls.

```go
starter := process.Timeout(5 * time.Second).Starter()
child, err := starter.Start(context.Background(), "go", "version")
if err != nil {
	return err
}
result, err := child.Wait()
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="runner.checkexit"></a>Runner.CheckExit

CheckExit returns a Runner that reports a nonzero child exit as an ExitError.
The default keeps nonzero exits in Result.ExitCode without returning an error.

```go
_, err := process.NewRunner().CheckExit().Run(context.Background(), "sh", "-c", "exit 7")
var exit *process.ExitError
if !errors.As(err, &exit) {
	return err
}
fmt.Println(exit.Result.ExitCode)
// 7
```

### <a id="runner.dir"></a>Runner.Dir

Dir returns a Runner using path as each child's working directory.

```go
result, err := process.NewRunner().Dir(os.TempDir()).Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="runner.disablebuffering"></a>Runner.DisableBuffering

DisableBuffering returns a Runner that streams output without retaining it.

```go
var output strings.Builder
result, err := process.NewRunner().Stdout(&output).DisableBuffering().
	Run(context.Background(), "printf", "ready")
if err != nil {
	return err
}
fmt.Println(output.String(), len(result.Stdout))
// ready 0
```

### <a id="runner.env"></a>Runner.Env

Env returns a Runner with one environment override. An empty value sets an
empty variable; use UnsetEnv to remove a variable from the child environment.

```go
result, err := process.NewRunner().Env("MODE", "production").Run(context.Background(), "env")
if err != nil {
	return err
}
fmt.Println(strings.Contains(result.Stdout, "MODE=production"))
// true
```

### <a id="runner.idletimeout"></a>Runner.IdleTimeout

IdleTimeout returns a Runner that cancels after d without stdout or stderr
activity. Any nonempty output chunk resets the limit, even without a newline.
A nonpositive duration disables this limit.

```go
_, err := process.NewRunner().IdleTimeout(time.Second).Run(context.Background(), "sleep", "10")
var timeout *process.TimeoutError
fmt.Println(errors.As(err, &timeout) && timeout.Idle)
// true
```

### <a id="runner.input"></a>Runner.Input

Input returns a Runner that supplies a fresh reader of input to each child.

```go
result, err := process.NewRunner().Input("request").Run(context.Background(), "cat")
if err != nil {
	return err
}
fmt.Println(result.Stdout)
// request
```

### <a id="runner.observeoutput"></a>Runner.ObserveOutput

ObserveOutput returns a runner that retains at most bytes for background observers.
Result capture is independent. Nonpositive values disable observation. Slow readers
receive ErrOutputLost; they never block the process or silently miss output.

```go
child, err := process.NewRunner().ObserveOutput(4096).Start(context.Background(), "go", "version")
if err != nil {
	return err
}
if err := child.WaitForOutput(context.Background(), "go version"); err != nil {
	return err
}
_, err = child.Wait()
if err != nil {
	return err
}
fmt.Println("version observed")
// version observed
```

### <a id="runner.outputlimit"></a>Runner.OutputLimit

OutputLimit returns a runner with a combined stdout and stderr budget per invocation.
Overflow stops the command, retains accepted output, and returns an OutputLimitError.
A nonpositive limit is unlimited.

```go
_, err := process.OutputLimit(4).Run(context.Background(), "go", "version")
var limit *process.OutputLimitError
fmt.Println(errors.As(err, &limit))
// true
```

### <a id="runner.start"></a>Runner.Start

Start starts a fresh command and reports startup failures immediately.
The returned handle supports the existing Process lifecycle methods. Its Wait
result follows this Runner's timeout and CheckExit policies.

```go
child, err := process.NewRunner().Start(context.Background(), "go", "version")
if err != nil {
	return err
}
result, err := child.Wait()
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="runner.stderr"></a>Runner.Stderr

Stderr returns a Runner that streams stderr to w as well as capturing it.
The caller owns w. A nil writer disables streaming.

```go
var output strings.Builder
result, err := process.NewRunner().Stderr(&output).Run(context.Background(), "sh", "-c", "printf warning >&2")
if err != nil {
	return err
}
fmt.Println(output.String(), result.Stderr)
// warning warning
```

### <a id="runner.stdout"></a>Runner.Stdout

Stdout returns a Runner that streams stdout to w as well as capturing it.
The caller owns w. A nil writer disables streaming.

```go
var output strings.Builder
result, err := process.NewRunner().Stdout(&output).Run(context.Background(), "printf", "ready")
if err != nil {
	return err
}
fmt.Println(output.String(), result.Stdout)
// ready ready
```

### <a id="runner.timeout"></a>Runner.Timeout

Timeout returns a Runner with an execution deadline starting at each Run or Start call.
A nonpositive duration disables this limit. The caller's context still applies.
Use WaitDelay and WithProcessTree to bound inherited output-pipe lifetimes.

```go
result, err := process.NewRunner().Timeout(5*time.Second).Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="runner.unsetenv"></a>Runner.UnsetEnv

UnsetEnv returns a Runner that removes key from each child's environment.

```go
result, err := process.NewRunner().Env("EXAMPLE_TOKEN", "test").UnsetEnv("EXAMPLE_TOKEN").
	Run(context.Background(), "env")
if err != nil {
	return err
}
fmt.Println(strings.Contains(result.Stdout, "EXAMPLE_TOKEN="))
// false
```

### <a id="runner.waitdelay"></a>Runner.WaitDelay

WaitDelay returns a Runner that bounds output-pipe draining after the child
exits or its context is canceled. A nonpositive duration leaves draining
unlimited. This does not interrupt a caller-owned writer blocked in Write.

```go
result, err := process.NewRunner().Timeout(5*time.Second).WaitDelay(time.Second).
	Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="runner.withprocesstree"></a>Runner.WithProcessTree

WithProcessTree returns a Runner that includes descendants in cancellation
and termination. The native ownership and platform limits match Cmd.WithProcessTree.

```go
runner := process.NewRunner().WithProcessTree().Timeout(5 * time.Second)
result, err := runner.Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="runner.withoutinheritingenv"></a>Runner.WithoutInheritingEnv

WithoutInheritingEnv returns a Runner that starts with an empty environment.
Explicit Env settings are retained. Executable lookup still uses the parent's
PATH, as with os/exec; use an absolute program path to control lookup.

```go
result, err := process.NewRunner().WithoutInheritingEnv().Env("MODE", "test").
	Run(context.Background(), "env")
if err != nil {
	return err
}
fmt.Println(strings.TrimSpace(result.Stdout))
// MODE=test
```

## Context

### <a id="timeout"></a>Timeout

Timeout returns a runner with an execution deadline starting at each invocation.
Use WaitDelay to bound inherited output-pipe draining.
Settings are local to the returned value; no global configuration is changed.

```go
result, err := process.Timeout(5*time.Second).Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="idletimeout"></a>IdleTimeout

IdleTimeout returns a runner that stops after d without output.
Settings are local to the returned value; no global configuration is changed.

```go
result, err := process.IdleTimeout(5*time.Second).Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="waitdelay"></a>WaitDelay

WaitDelay returns a runner with bounded output-pipe draining.
Settings are local to the returned value; no global configuration is changed.

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
result, err := process.Timeout(5*time.Second).
	WithProcessTree().
	WaitDelay(250*time.Millisecond).
	OutputLimit(1<<20).
	CheckExit().
	Env("GOTOOLCHAIN", "local").
	Run(ctx, "go", "env", "GOTOOLCHAIN")
if err != nil {
	return err
}
fmt.Print(result.Stdout)
// local
```

<a id="context-&amp;-cancellation"></a>

### <a id="withcontext"></a>WithContext

WithContext binds the command to a context. A nil context is normalized to
context.Background when execution begins.

```go
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()
res, err := process.Command("go", "env", "GOOS").WithContext(ctx).Run()
if err != nil {
	return err
}
fmt.Println(res.ExitCode == 0)
// true
```

### <a id="withdeadline"></a>WithDeadline

WithDeadline sets an absolute deadline shared by repeated executions.
Replacing a deadline retains the context previously supplied through WithContext as its parent.

```go
res, err := process.Command("go", "env", "GOOS").WithDeadline(time.Now().Add(2 * time.Second)).Run()
if err != nil {
	return err
}
fmt.Println(res.ExitCode == 0)
// true
```

### <a id="withtimeout"></a>WithTimeout

WithTimeout sets a deadline measured from configuration time, shared by repeated executions.
Replacing a timeout retains the context previously supplied through WithContext as its parent.

```go
res, err := process.Command("go", "env", "GOOS").WithTimeout(2 * time.Second).Run()
if err != nil {
	return err
}
fmt.Println(res.ExitCode == 0)
// true
```

## Working Directory

### <a id="dir"></a>Dir

Dir returns a runner using path as its working directory.
Settings are local to the returned value; no global configuration is changed.

```go
result, err := process.Dir(os.TempDir()).Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

## Environment

<a id="environment-&amp;-i/o-control"></a>

<a id="environment-&amp;-io-control"></a>

### <a id="env"></a>Env

Env returns a runner with one environment override.
Settings are local to the returned value; no global configuration is changed.

```go
result, err := process.Env("GOTOOLCHAIN", "local").Run(context.Background(), "go", "env", "GOTOOLCHAIN")
if err != nil {
	return err
}
fmt.Println(strings.TrimSpace(result.Stdout) == "local")
// true
```

### <a id="unsetenv"></a>UnsetEnv

UnsetEnv returns a runner that removes key from the inherited environment.
Settings are local to the returned value; no global configuration is changed.

```go
result, err := process.UnsetEnv("PROCESS_EXAMPLE_UNUSED").Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="withoutinheritingenv"></a>WithoutInheritingEnv

WithoutInheritingEnv returns a runner that inherits no environment variables.
Settings are local to the returned value; no global configuration is changed.

```go
result, err := process.WithoutInheritingEnv().Env("PATH", os.Getenv("PATH")).Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="cmd.env"></a>Cmd.Env

Env adds environment variables to the command.

```go
cmd := process.Command("go", "env", "GOOS").Env("MODE=prod")
fmt.Println(strings.Contains(strings.Join(cmd.EnvList(), ","), "MODE=prod"))
// true
```

### <a id="envappend"></a>EnvAppend

EnvAppend merges variables into the inherited environment.

```go
cmd := process.Command("go", "env", "GOOS").EnvAppend(map[string]string{"A": "1"})
fmt.Println(strings.Contains(strings.Join(cmd.EnvList(), ","), "A=1"))
// true
```

### <a id="envinherit"></a>EnvInherit

EnvInherit restores default environment inheritance.

```go
cmd := process.Command("go", "env", "GOOS").EnvInherit()
fmt.Println(len(cmd.EnvList()) > 0)
// true
```

### <a id="envlist"></a>EnvList

EnvList returns the environment list for execution.

```go
cmd := process.Command("go", "env", "GOOS").EnvOnly(map[string]string{"A": "1"})
fmt.Println(strings.Join(cmd.EnvList(), ","))
// A=1
```

### <a id="envonly"></a>EnvOnly

EnvOnly ignores the parent environment.

```go
cmd := process.Command("go", "env", "GOOS").EnvOnly(map[string]string{"A": "1"})
fmt.Println(strings.Join(cmd.EnvList(), ","))
// A=1
```

## Input

### <a id="input"></a>Input

Input returns a runner that supplies a fresh copy of input to each command.
Settings are local to the returned value; no global configuration is changed.

```go
result, err := process.Input("request").Run(context.Background(), "cat")
if err != nil {
	return err
}
fmt.Println(result.Stdout)
// request
```

### <a id="stdinstring"></a>StdinString

StdinString sets stdin from a string.

```go
out, err := process.Command("cat").
	StdinString("hi").
	Output()
if err != nil {
	return err
}
fmt.Println(out)
// hi
```

### <a id="stdinbytes"></a>StdinBytes

StdinBytes sets stdin from a copy of bytes so later caller mutation cannot
change the command input.

```go
out, err := process.Command("cat").
	StdinBytes([]byte("hi")).
	Output()
if err != nil {
	return err
}
fmt.Println(out)
// hi
```

### <a id="stdinfile"></a>StdinFile

StdinFile sets stdin from a file.

```go
file, err := os.CreateTemp("", "process-input-*")
if err != nil {
	return err
}
defer os.Remove(file.Name())
defer file.Close()
if _, err := file.WriteString("hello"); err != nil {
	return err
}
if _, err := file.Seek(0, 0); err != nil {
	return err
}
output, err := process.Command("cat").StdinFile(file).Output()
if err != nil {
	return err
}
fmt.Println(output)
// hello
```

### <a id="stdinreader"></a>StdinReader

StdinReader borrows an io.Reader without taking ownership of closing it.
A blocked Read needs cancellation or closure controlled by the reader's owner.
Execution deadlines and WaitDelay cannot interrupt arbitrary reader code.

```go
out, err := process.Command("cat").
	StdinReader(strings.NewReader("hi")).
	Output()
if err != nil {
	return err
}
fmt.Println(out)
// hi
```

## Output

### <a id="disablebuffering"></a>DisableBuffering

DisableBuffering returns a runner that streams output without retaining it.
Settings are local to the returned value; no global configuration is changed.

```go
result, err := process.DisableBuffering().Stdout(io.Discard).Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(len(result.Stdout))
// 0
```

### <a id="outputlimit"></a>OutputLimit

OutputLimit returns a runner that stops after more than bytes of stdout and stderr.
Settings are local to the returned value; no global configuration is changed.

```go
_, err := process.OutputLimit(4).Run(context.Background(), "go", "version")
var limit *process.OutputLimitError
fmt.Println(errors.As(err, &limit))
// true
```

### <a id="linelimit"></a>LineLimit

LineLimit stops the pipeline if a callback line exceeds bytes before its newline.
It bounds OnStdout and OnStderr buffers, including PTY callbacks. The oversized
line is not delivered as a truncated callback. A nonpositive limit is unlimited.
Capture remains independently controlled by OutputLimit and DisableBuffering.

```go
_, err := process.Command("go", "version").DisableBuffering().LineLimit(4).
	OnStdout(func(line string) { fmt.Println(line) }).Run()

var limit *process.OutputLimitError
fmt.Println(errors.As(err, &limit) && limit.Line)
// true
```

### <a id="cmd.disablebuffering"></a>Cmd.DisableBuffering

DisableBuffering stops retaining this stage's stdout and stderr in results.
Custom writers, callbacks, and pipeline connections still receive output.
CombinedOutput also returns no captured bytes for this stage. Line callbacks
retain an unfinished line until its newline or the end of the stream.

```go
var output strings.Builder
result, err := process.Command("go", "env", "GOOS").
	StdoutWriter(&output).
	DisableBuffering().
	Run()
if err != nil {
	return err
}
fmt.Println("streamed:", output.Len() > 0, "captured bytes:", len(result.Stdout))
// streamed: true captured bytes: 0
```

### <a id="cmd.outputlimit"></a>Cmd.OutputLimit

OutputLimit stops the pipeline when this stage emits more than bytes across stdout and stderr.
It retains and forwards the accepted prefix and returns an OutputLimitError.
The limit also applies with DisableBuffering. A nonpositive limit is unlimited.

```go
_, err := process.Command("go", "version").OutputLimit(4).Run()
var limit *process.OutputLimitError
fmt.Println(errors.As(err, &limit))
// true
```

### <a id="outputlimiterror.error"></a>OutputLimitError.Error

Error describes the exceeded budget without including command output.

```go
err := &process.OutputLimitError{Limit: 4}
fmt.Println(err.Error())
// process: output exceeds 4 bytes
```

## Streaming

### <a id="stdout"></a>Stdout

Stdout returns a runner that streams standard output to w while capturing it.
Settings are local to the returned value; no global configuration is changed.

```go
var output strings.Builder
result, err := process.Stdout(&output).Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(output.Len() > 0 && result.Stdout == output.String())
// true
```

### <a id="stderr"></a>Stderr

Stderr returns a runner that streams standard error to w while capturing it.
Settings are local to the returned value; no global configuration is changed.

```go
var output strings.Builder
// An invalid flag makes the Go tool write to stderr.
result, err := process.Stderr(&output).Run(context.Background(), "go", "version", "-invalid-flag")
if err != nil {
	return err
}
fmt.Println(output.Len() > 0 && result.Stderr == output.String())
// true
```

### <a id="observeoutput"></a>ObserveOutput

ObserveOutput creates fresh runner settings with bounded output observation.

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
child, err := process.ObserveOutput(4096).Start(ctx, "go", "version")
if err != nil {
	return err
}
if err := child.WaitForOutput(ctx, "go version"); err != nil {
	return err
}
if _, err := child.Wait(); err != nil {
	return err
}
fmt.Println("version observed")
// version observed
```

### <a id="chunks"></a>Chunks

Chunks iterates from the start of this process's output with an independent cursor.
Enable ObserveOutput before Start. Cancellation ends this reader without canceling
execution. History loss is reported as ErrOutputLost. Completed history can be replayed.

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
child, err := process.ObserveOutput(4096).DisableBuffering().Start(ctx, "go", "version")
if err != nil {
	return err
}
var output strings.Builder
for chunk, err := range child.Chunks(ctx) {
	if err != nil { return err }
	output.WriteString(chunk.Text)
}
result, err := child.Wait()
if err != nil {
	return err
}
fmt.Printf("version streamed: %t\ncaptured bytes: %d\n", strings.Contains(output.String(), "go version"), len(result.Stdout))
// version streamed: true
// captured bytes: 0
```

### <a id="waitforoutput"></a>WaitForOutput

WaitForOutput waits for text on one stage and stream, including split writes and
output received before this call. It returns io.EOF if the process closes output
without a match. A canceled wait does not cancel the process. The marker cannot
exceed the observation byte budget. Output loss is always reported.

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
child, err := process.ObserveOutput(4096).Start(ctx, "go", "version")
if err != nil {
	return err
}
if err := child.WaitForOutput(ctx, "go version"); err != nil {
	return err
}
if _, err := child.Wait(); err != nil {
	return err
}
fmt.Println("output matched")
// output matched
```

### <a id="cmd.observeoutput"></a>Cmd.ObserveOutput

ObserveOutput enables bounded observation for the entire command pipeline.
Configure it before Start. Nonpositive values disable observation.

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
child := process.Command("go", "version").WithContext(ctx).ObserveOutput(4096).Start()
if err := child.WaitForOutput(ctx, "go version"); err != nil {
	return err
}
if _, err := child.Wait(); err != nil {
	return err
}
fmt.Println("version observed")
// version observed
```

### <a id="onstderr"></a>OnStderr

OnStderr registers a line callback for stderr. The final unterminated line is
delivered after the process exits. Output callbacks and writers are serialized
across one pipeline.

```go
if _, err := process.Command("sh", "-c", "printf 'warning\\n' >&2").
	OnStderr(func(line string) { fmt.Println(line) }).Run(); err != nil {
	return err
}
// warning
```

### <a id="onstdout"></a>OnStdout

OnStdout registers a line callback for stdout. The final unterminated line is
delivered after the process exits. Output callbacks and writers are serialized
across one pipeline.

```go
if _, err := process.Command("printf", "hi\n").
	OnStdout(func(line string) { fmt.Println(line) }).
	Run(); err != nil {
	return err
}
// hi
```

### <a id="stderrwriter"></a>StderrWriter

StderrWriter sets a raw writer for stderr.

When the writer is a terminal and no line callbacks or combined output are enabled,
process passes stderr through directly and does not buffer it for results.
Writer failures are returned as ErrExec after already received bytes are captured.

```go
var output strings.Builder
if _, err := process.Command("sh", "-c", "printf warning >&2").StderrWriter(&output).Run(); err != nil {
	return err
}
fmt.Println(output.String())
// warning
```

### <a id="stdoutwriter"></a>StdoutWriter

StdoutWriter sets a raw writer for stdout.

When the writer is a terminal and no line callbacks or combined output are enabled,
process passes stdout through directly and does not buffer it for results.
Writer failures are returned as ErrExec after already received bytes are captured.

```go
var out strings.Builder
if _, err := process.Command("printf", "hello").
	StdoutWriter(&out).
	Run(); err != nil {
	return err
}
fmt.Print(out.String())
// hello
```

### <a id="withpty"></a>WithPTY

WithPTY attaches stdout/stderr to a pseudo-terminal.

When enabled, stdout and stderr are merged into a single stream. OnStdout and
OnStderr both receive the same lines, and Result.Stderr remains empty.
Platforms without PTY support return an error when the command runs.

```go
if _, err := process.Command("printf", "hi").
	WithPTY().
	OnStdout(func(line string) { fmt.Println(line) }).
	Run(); err != nil {
	return err
}
// hi
```

## Process

### <a id="done"></a>Done

Done returns a channel that closes after all pipeline stages exit and their
output is collected. Wait can then retrieve the immutable result without blocking.

```go
proc := process.Command("go", "env", "GOOS").Start()
<-proc.Done()
result, err := proc.Wait()
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="wait"></a>Wait

Wait waits for the command to complete and returns the result and any error.

```go
proc := process.Command("go", "version").Start()
result, err := proc.Wait()
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="stop"></a>Stop

Stop requests portable shutdown, waits for grace, and then escalates to termination.
Unix uses SIGTERM; other platforms use immediate termination. ctx bounds this
call, including output collection. Cancellation also requests immediate termination.
If collection outlives ctx, the returned result carries the context error; Wait
can still collect the final result later. Caller-owned blocking readers and
writers remain the caller's responsibility. A completed process returns its existing result.

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
child, err := process.WithProcessTree().Start(ctx, "go", "version")
if err != nil {
	return err
}
if _, err := child.Stop(ctx, time.Second); err != nil {
	return err
}
fmt.Println("process stopped:", !child.Running())
// process stopped: true
```

### <a id="pid"></a>PID

PID returns the first pipeline stage's assigned process ID, or zero if no
stage started. The ID remains available after completion and can be reused by the OS.

```go
proc := process.Command("go", "env", "GOOS").Start()
if _, err := proc.Wait(); err != nil {
	return err
}
fmt.Println(proc.PID() > 0)
// true
```

### <a id="gracefulshutdown"></a>GracefulShutdown

GracefulShutdown sends a signal and escalates to kill after the timeout.

```go
proc := process.Command("sleep", "10").Start()
if err := proc.GracefulShutdown(os.Interrupt, time.Second); err != nil {
	return err
}
result, err := proc.Wait()
if err != nil {
	return err
}
fmt.Println(result.ExitCode != 0)
// true
```

### <a id="interrupt"></a>Interrupt

Interrupt sends an interrupt signal to the process.

```go
proc := process.Command("sleep", "10").Start()
if err := proc.Interrupt(); err != nil {
	return err
}
result, err := proc.Wait()
if err != nil {
	return err
}
fmt.Println(result.ExitCode != 0)
// true
```

### <a id="killafter"></a>KillAfter

KillAfter terminates the process after the given duration.

```go
proc := process.Command("sleep", "10").Start()
proc.KillAfter(100 * time.Millisecond)
result, err := proc.Wait()
if err != nil {
	return err
}
fmt.Println(result.ExitCode != 0)
// true
```

### <a id="pids"></a>PIDs

PIDs returns an independent slice of assigned process IDs in pipeline order.
IDs describe started stages, including stages that have already exited.

```go
proc := process.Command("go", "env", "GOOS").Start()
if _, err := proc.Wait(); err != nil {
	return err
}
fmt.Println(len(proc.PIDs()))
// 1
```

### <a id="running"></a>Running

Running reports whether a started pipeline is still collecting its result.
It returns false for an unstarted handle and after Done closes.

```go
proc := process.Command("go", "env", "GOOS").Start()
if _, err := proc.Wait(); err != nil {
	return err
}
fmt.Println(proc.Running())
// false
```

### <a id="send"></a>Send

Send sends a signal to the process.

```go
proc := process.Command("sleep", "10").Start()
if err := proc.Send(os.Interrupt); err != nil {
	return err
}
result, err := proc.Wait()
if err != nil {
	return err
}
fmt.Println(result.ExitCode != 0)
// true
```

### <a id="terminate"></a>Terminate

Terminate kills the process immediately.

```go
proc := process.Command("sleep", "10").Start()
if err := proc.Terminate(); err != nil {
	return err
}
result, err := proc.Wait()
if err != nil {
	return err
}
fmt.Println(result.ExitCode != 0)
// true
```

## Results

### <a id="checkexit"></a>CheckExit

CheckExit returns a runner that reports nonzero exits as an ExitError.
Settings are local to the returned value; no global configuration is changed.

```go
result, err := process.CheckExit().Env("GOTOOLCHAIN", "local").Run(context.Background(), "go", "env", "GOTOOLCHAIN")
if err != nil {
	return err
}
fmt.Print(result.Stdout)
// local
```

### <a id="cmd.checkexit"></a>Cmd.CheckExit

CheckExit reports a nonzero selected exit status as an ExitError.
The setting applies to the entire pipeline and to decoding, output, and background execution.
PipeStrict checks the first failed stage; PipeBestEffort checks the last stage.
A selected execution error takes priority over its exit status.
PipelineResults keeps each stage's raw status.

```go
type Toolchain struct {
	Mode string `json:"GOTOOLCHAIN"`
}
toolchain, err := process.Command("go", "env", "-json", "GOTOOLCHAIN").
	Env("GOTOOLCHAIN=local").
	CheckExit().
	DecodeJSON().As[Toolchain]()
if err != nil {
	return err
}
fmt.Println(toolchain.Mode)
// local
```

### <a id="ok"></a>OK

OK reports whether the command exited cleanly without errors.

```go
res, err := process.Command("go", "env", "GOOS").Run()
if err != nil {
	return err
}
fmt.Println(res.OK())
// true
```

### <a id="isexitcode"></a>IsExitCode

IsExitCode reports whether the exit code matches.

```go
res, err := process.Command("go", "env", "GOOS").Run()
if err != nil {
	return err
}
fmt.Println(res.IsExitCode(0))
// true
```

### <a id="ensuresuccessful"></a>EnsureSuccessful

EnsureSuccessful returns the execution error or an ExitError for a nonzero
status. It returns nil for success and does not change the Result.

```go
result, err := process.Command("go", "version").Run()
if err != nil {
	return err
}
fmt.Println(result.EnsureSuccessful() == nil)
// true
```

### <a id="issignal"></a>IsSignal

IsSignal reports whether the command terminated due to a signal.

```go
res, err := process.Command("go", "env", "GOOS").Run()
if err != nil {
	return err
}
fmt.Println(res.IsSignal(os.Interrupt))
// false
```

### <a id="withsignal"></a>WithSignal

WithSignal returns a copy with the supplied termination signal.
It allows executors and test fakes to construct signal outcomes without changing exit status.

```go
result := (process.Result{ExitCode: -1}).WithSignal(os.Kill)
fmt.Println("terminated:", result.IsSignal(os.Kill))
// terminated: true
```

## Testing

### <a id="processtest.fake"></a>processtest.Fake

Inject process.Executor into application code. Queue results on a separate fake for each test, then inspect its calls. Unexpected commands return an error and never start a real process.

```go
status := func(ctx context.Context, commands process.Executor) (string, error) {
	result, err := commands.Run(ctx, "git", "status", "--short")
	if err != nil {
		return "", err
	}
	if err := result.EnsureSuccessful(); err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Stdout), nil
}
var fake processtest.Fake
fake.Queue(process.Result{Stdout: " M README.md\n"})
output, err := status(context.Background(), &fake)
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(output)

call := fake.Calls()[0]
fmt.Println(call.Name, strings.Join(call.Args, " "))

_, err = fake.Run(context.Background(), "unexpected-command")
fmt.Println(errors.Is(err, processtest.ErrUnexpectedCommand))
// M README.md
// git status --short
// true
```

### <a id="runner.settings"></a>Runner.Settings

Settings returns an independent configuration snapshot without starting a command
or reading the inherited environment. Use it in application factories to verify
execution policy before returning an Executor or Starter.

```go
settings := process.Dir("imports").Env("MODE", "validate").
	Input("product,price\nCoffee,12\n").Timeout(30*time.Second).CheckExit().Settings()
fmt.Println(settings.Dir, settings.Env["MODE"], settings.Timeout, settings.CheckExit)
// imports validate 30s true
```

### <a id="processtest.fake.respond"></a>processtest.Fake.Respond

Match exact executable names and arguments to keep concurrent command responses deterministic.

```go
var fake processtest.Fake
fake.Respond("importer", []string{"products.csv"}, process.Result{Stdout: "imported 3 products"})
fake.Respond("renderer", []string{"catalog"}, process.Result{Stdout: "rendered catalog"})
results, err := process.NewGroup(2).Using(&fake).Run(context.Background(), process.Invocation{Name: "importer", Args: []string{"products.csv"}}, process.Invocation{Name: "renderer", Args: []string{"catalog"}})
if err != nil {
	fmt.Println(err)
	return
}
fmt.Printf("%s\n%s\n", results[0].Stdout, results[1].Stdout)
// imported 3 products
// rendered catalog
```

### <a id="processtest.fake.respondfunc"></a>processtest.Fake.RespondFunc

Compute repeated fake responses from an independent call and explicit configuration snapshot.

```go
var fake processtest.Fake
fake.RespondFunc("counter", []string{"--lines"}, func(ctx context.Context, call processtest.RecordedCall) process.Result {
	return process.Result{Stdout: fmt.Sprintf("%d products", strings.Count(call.Settings.Input, "\n"))}
})
result, err := fake.Executor(process.Input("Coffee\nTea\n")).Run(context.Background(), "counter", "--lines")
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(result.Stdout)
// 2 products
```

### <a id="processtest.fake.assertran"></a>processtest.Fake.AssertRan

Use test assertions for exact arguments, counts, complete call order, and predicates.

```go
func TestCommandAssertions(t *testing.T) {
	var fake processtest.Fake
	fake.AssertNothingRan(t)
	fake.Respond("builder", []string{"--check"}, process.Result{}, process.Result{})
	for range 2 {
		if _, err := fake.Run(context.Background(), "builder", "--check"); err != nil {
			t.Fatal(err)
		}
	}
	fake.AssertRan(t, "builder", "--check")
	fake.AssertRanTimes(t, 2, "builder", "--check")
	fake.AssertNotRan(t, "publisher", "--upload")
	fake.AssertRanInOrder(t,
		processtest.Call{Name: "builder", Args: []string{"--check"}},
		processtest.Call{Name: "builder", Args: []string{"--check"}},
	)
	fake.AssertRanWhere(t, func(call processtest.RecordedCall) bool {
		return call.Name == "builder" && len(call.Args) == 1 && call.Args[0] == "--check"
	})
}
```

### <a id="processtest.fake.executor"></a>processtest.Fake.Executor

Pass fake.Executor as a configuration factory and inspect recorded settings without starting a process.

```go
var fake processtest.Fake
fake.Queue(process.Result{Stdout: "validated 2 products"})
validate := func(ctx context.Context, executors func(process.Runner) process.Executor) (process.Result, error) {
	return executors(process.Dir("imports").Input("Coffee\nTea\n").CheckExit()).Run(ctx, "validator", "--validate")
}
result, err := validate(context.Background(), fake.Executor)
if err != nil {
	fmt.Println(err)
	return
}
call := fake.Records()[0]
fmt.Printf("%s\n%s %s %t\n", result.Stdout, call.Name, call.Settings.Dir, call.Settings.CheckExit)
// validated 2 products
// validator imports true
```

### <a id="processtest.fake.start"></a>processtest.Fake.Start

Inject process.Starter to test background work. Queue a child, complete it under test control, and inspect recorded commands without starting a program.

```go
launch := func(ctx context.Context, starter process.Starter) (process.Child, error) {
	return starter.Start(ctx, "importer", "--source", "products.csv")
}
var fake processtest.Fake
child := new(processtest.Child)
fake.RespondStart("importer", []string{"--source", "products.csv"}, child, nil)
running, err := launch(context.Background(), &fake)
if err != nil {
	fmt.Println(err)
	return
}
child.Complete(process.Result{Stdout: "imported 3 rows"})
<-running.Done()
result, err := running.Wait()
if err != nil {
	fmt.Println(err)
	return
}
fmt.Println(result.Stdout, fake.Calls()[0].Name)
// imported 3 rows importer
```

### <a id="processtest.child.waitforoutput"></a>processtest.Child.WaitForOutput

Supply readiness output and final outcomes without starting a real service.

```go
child := processtest.NewChild(4096)
if err := child.Emit(process.OutputChunk{Stream: process.StdoutStream, Text: "listening on port 8080"}); err != nil {
	fmt.Println(err)
	return
}
if err := child.WaitForOutput(context.Background(), "listening"); err != nil {
	fmt.Println(err)
	return
}
child.Complete(process.Result{Stdout: "service stopped"})
result, err := child.Stop(context.Background(), 0)
if err != nil {
	fmt.Println(err)
	return
}
fmt.Printf("service ready\n%s\n", result.Stdout)
// service ready
// service stopped
```

## Groups

### <a id="newgroup"></a>NewGroup

NewGroup returns a group using default process settings. Concurrency must be
positive; Run reports an invalid value before starting any commands.

```go
results, err := process.NewGroup(2).Run(context.Background(),
	process.Invocation{Name: "go", Args: []string{"version"}},
	process.Invocation{Name: "go", Args: []string{"env", "GOOS"}},
)
if err != nil {
	return err
}
fmt.Println(len(results), results[0].OK(), results[1].OK())
// 2 true true
```

### <a id="group.using"></a>Group.Using

Using returns a group using executor for every command. Use a Runner to share
settings or a scoped processtest.Fake in application tests.

```go
results, err := process.NewGroup(2).Using(process.Env("GOTOOLCHAIN", "local").Timeout(5*time.Second).CheckExit()).
	Run(context.Background(), process.Invocation{Name: "go", Args: []string{"env", "GOTOOLCHAIN"}})

if err != nil {
	return err
}
fmt.Print(results[0].Stdout)
// local
```

### <a id="group.failfast"></a>Group.FailFast

FailFast returns a group that cancels running commands and skips pending
commands after the first execution error. Use CheckExit on the injected runner
when a nonzero exit should trigger cancellation. The default collects all results.

```go
results, err := process.NewGroup(1).Using(process.CheckExit()).FailFast().
	Run(context.Background(),
		process.Invocation{Name: "go", Args: []string{"process-example-missing-command"}},
		process.Invocation{Name: "go", Args: []string{"version"}},
	)
var failed *process.InvocationError
if !errors.As(err, &failed) {
	return fmt.Errorf("expected a failed command, got %v", err)
}
fmt.Println("failed command index:", failed.Index)
// failed command index: 0
fmt.Println("pending command:", results[1].Err)
// pending command: context canceled
```

### <a id="group.run"></a>Group.Run

Run executes at most the configured number of commands concurrently and waits
for every started command. Results follow input order; their Err fields retain
individual failures. The returned error joins InvocationError values in that
same order, retaining each input index and requested command.
Pending commands receive a cancellation result without invoking the executor.
Nonzero exits remain data unless the executor reports them as errors.

```go
results, err := process.NewGroup(1).Run(context.Background(), process.Invocation{Name: "go", Args: []string{"version"}})
if err != nil {
	return err
}
fmt.Println(results[0].OK())
// true
```

### <a id="invocationerror.error"></a>InvocationError.Error

Error identifies the command without including potentially sensitive arguments.

```go
failure := &process.InvocationError{Index: 1, Command: process.Invocation{Name: "importer"}, Err: errors.New("input unavailable")}
fmt.Println(failure.Error())
// process: command 1 (importer): input unavailable
```

### <a id="invocationerror.unwrap"></a>InvocationError.Unwrap

Unwrap preserves errors.Is and errors.As for the execution failure.

```go
cause := errors.New("input unavailable")
failure := &process.InvocationError{Err: cause}
fmt.Println(failure.Unwrap() == cause)
// true
```

## Construction

### <a id="command"></a>Command

Command constructs a new command without executing it.

```go
cmd := process.Command("printf", "hello")
out, err := cmd.Output()
if err != nil {
	return err
}
fmt.Print(out)
// hello
```

## Decoding

### <a id="decodejson"></a>DecodeJSON

DecodeJSON configures JSON decoding for this command.
Decoding reads from stdout by default; use FromStdout, FromStderr, or FromCombined to select a source.

```go
type payload struct {
	Name string `json:"name"`
}
var out payload
if err := process.Command("printf", `{"name":"gopher"}`).
	DecodeJSON().
	Into(&out); err != nil {
	return err
}
fmt.Println(out.Name)
// gopher
```

### <a id="streamjson"></a>StreamJSON

StreamJSON starts the command on iteration and decodes successive JSON values
from the last stage's stdout. A JSON array is one value. Each iteration starts
a new execution. Output is not retained in Result. A nonzero selected exit
status yields an ExitError after any complete records. Breaking the loop
cancels and waits for the pipeline. Use WithProcessTree for descendants.

```go
type User struct { Name string }
cmd := process.Command("printf", "%s\n", `{"Name":"Alice"}`, `{"Name":"Bob"}`)
for user, err := range cmd.StreamJSON[User](context.Background()) {
	if err != nil {
		return err
	}
	fmt.Println(user.Name)
	// Alice
	// Bob
}
```

### <a id="decodeyaml"></a>DecodeYAML

DecodeYAML configures YAML decoding for this command.
Decoding reads from stdout by default; use FromStdout, FromStderr, or FromCombined to select a source.

```go
type payload struct {
	Name string `yaml:"name"`
}
var out payload
if err := process.Command("printf", "name: gopher").
	DecodeYAML().
	Into(&out); err != nil {
	return err
}
fmt.Println(out.Name)
// gopher
```

### <a id="as"></a>As

As executes the command and decodes its selected output into T.

```go
type Product struct {
	Name string `json:"name"`
}
product, err := process.Command("printf", `{"name":"Coffee"}`).DecodeJSON().As[Product]()
if err != nil {
	return err
}
fmt.Println(product.Name)
// Coffee
```

### <a id="into"></a>Into

Into executes the command and decodes into dst.

```go
type payload struct {
	Name string `json:"name"`
}
var out payload
if err := process.Command("printf", `{"name":"gopher"}`).
	DecodeJSON().
	Into(&out); err != nil {
	return err
}
fmt.Println(out.Name)
// gopher
```

### <a id="decode"></a>Decode

Decode configures a custom decoder for this command.
Decoding reads from stdout by default; use FromStdout, FromStderr, or FromCombined to select a source.

```go
type payload struct {
	Name string
}
decoder := process.DecoderFunc(func(data []byte, dst any) error {
	out, ok := dst.(*payload)
	if !ok {
		return fmt.Errorf("expected *payload")
	}
	_, val, ok := strings.Cut(string(data), "=")
	if !ok {
		return fmt.Errorf("invalid payload")
	}
	out.Name = val
	return nil
})
var out payload
if err := process.Command("printf", "name=gopher").
	Decode(decoder).
	Into(&out); err != nil {
	return err
}
fmt.Println(out.Name)
// gopher
```

### <a id="decodewith"></a>DecodeWith

DecodeWith executes the command and decodes stdout into dst.

```go
type payload struct {
	Name string `json:"name"`
}
var out payload
if err := process.Command("printf", `{"name":"gopher"}`).
	DecodeWith(&out, process.DecoderFunc(json.Unmarshal)); err != nil {
	return err
}
fmt.Println(out.Name)
// gopher
```

### <a id="decoderfunc.decode"></a>DecoderFunc.Decode

Decode implements Decoder.

```go
decoder := process.DecoderFunc(json.Unmarshal)
var product struct {
	Name string `json:"name"`
}
if err := decoder.Decode([]byte(`{"name":"Coffee"}`), &product); err != nil {
	return err
}
fmt.Println(product.Name)
// Coffee
```

### <a id="fromcombined"></a>FromCombined

FromCombined decodes from combined stdout+stderr.

```go
type payload struct {
	Name string `json:"name"`
}
var out payload
if err := process.Command("sh", "-c", `printf '{"name":"gopher"}'`).
	DecodeJSON().
	FromCombined().
	Into(&out); err != nil {
	return err
}
fmt.Println(out.Name)
// gopher
```

### <a id="fromstderr"></a>FromStderr

FromStderr decodes from stderr.

```go
type payload struct {
	Name string `json:"name"`
}
var out payload
if err := process.Command("sh", "-c", `printf '{"name":"gopher"}' 1>&2`).
	DecodeJSON().
	FromStderr().
	Into(&out); err != nil {
	return err
}
fmt.Println(out.Name)
// gopher
```

### <a id="fromstdout"></a>FromStdout

FromStdout decodes from stdout (default).

```go
type payload struct {
	Name string `json:"name"`
}
var out payload
if err := process.Command("printf", `{"name":"gopher"}`).
	DecodeJSON().
	FromStdout().
	Into(&out); err != nil {
	return err
}
fmt.Println(out.Name)
// gopher
```

### <a id="trim"></a>Trim

Trim trims whitespace before decoding.

```go
type payload struct {
	Name string `json:"name"`
}
var out payload
if err := process.Command("printf", "  {\"name\":\"gopher\"}  ").
	DecodeJSON().
	Trim().
	Into(&out); err != nil {
	return err
}
fmt.Println(out.Name)
// gopher
```

## Pipelining

<a id="pipelining-1"></a>

<a id="pipelining-2"></a>

### <a id="pipe"></a>Pipe

Pipe appends a new command to the pipeline. Pipelines run on all platforms.
Configuration called on the returned Cmd applies to the new stage; configure
the current stage before Pipe when it needs different environment, context, or I/O.

```go
out, err := process.Command("printf", "go").
	Pipe("tr", "a-z", "A-Z").
	OutputTrimmed()
if err != nil {
	return err
}
fmt.Println(out)
// GO
```

### <a id="pipelineresults"></a>PipelineResults

PipelineResults executes the command and returns per-stage results and the first
execution error. Non-zero exit codes remain data in their corresponding Result.
With CheckExit, the returned error follows the selected pipeline exit policy
while the individual stage results remain unchanged.

```go
results, err := process.Command("printf", "go").Pipe("tr", "a-z", "A-Z").PipelineResults()
if err != nil {
	return err
}
fmt.Println(results[0].Stdout, results[1].Stdout)
// go GO
```

### <a id="pipebesteffort"></a>PipeBestEffort

PipeBestEffort selects the last stage as the primary result while surfacing the
first execution error. Every stage is started concurrently.

```go
res, err := process.Command("false").
	Pipe("printf", "ok").
	PipeBestEffort().
	Run()
if err != nil {
	return err
}
fmt.Print(res.Stdout)
// ok
```

### <a id="pipestrict"></a>PipeStrict

PipeStrict selects the first stage with an execution error or non-zero exit as
the primary result. Every stage is still started concurrently.

```go
res, err := process.Command("false").
	Pipe("printf", "ok").
	PipeStrict().
	Run()
if err != nil {
	return err
}
fmt.Println(res.ExitCode != 0)
// true
```

## OS Controls

### <a id="withprocesstree"></a>WithProcessTree

WithProcessTree returns a runner that includes descendants in cancellation and termination.
Settings are local to the returned value; no global configuration is changed.

```go
result, err := process.WithProcessTree().Run(context.Background(), "go", "version")
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="cmd.withprocesstree"></a>Cmd.WithProcessTree

WithProcessTree includes descendants when canceling or terminating a command.
It owns a process group on Linux and macOS and a job object on Windows.
Surviving members are terminated when the direct child exits. Unix children
that create another group or session leave this scope. Unsupported platforms
return an error before starting the command. The option applies to every
stage in a pipeline and preserves the default behavior of other commands.

```go
result, err := process.Command("go", "version").WithProcessTree().Run()
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="creationflags"></a>CreationFlags

CreationFlags is a no-op on non-Windows platforms; on Windows it sets process creation flags.

```go
result, err := process.Command("go", "version").CreationFlags(process.CreateNewProcessGroup).Run()
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="hidewindow"></a>HideWindow

HideWindow is a no-op on non-Windows platforms; on Windows it hides console windows.

```go
result, err := process.Command("go", "version").HideWindow(true).Run()
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="pdeathsig"></a>Pdeathsig

Pdeathsig signals the child when its creating OS thread exits on Linux.
It is a no-op on other platforms.

```go
out, err := process.Command("printf", "ok").Pdeathsig(syscall.SIGTERM).Output()
if err != nil {
	return err
}
fmt.Print(out)
// ok
```

### <a id="setpgid"></a>Setpgid

Setpgid places the child in a new process group for group signals.

```go
out, err := process.Command("printf", "ok").Setpgid(true).Output()
if err != nil {
	return err
}
fmt.Print(out)
// ok
```

### <a id="setsid"></a>Setsid

Setsid starts the child in a new session, detaching it from the terminal.

```go
out, err := process.Command("printf", "ok").Setsid(true).Output()
if err != nil {
	return err
}
fmt.Print(out)
// ok
```

## Shadow Print

<a id="security-and-logging"></a>

### <a id="shadowprint"></a>ShadowPrint

ShadowPrint configures shadow printing for this command chain.

```go
result, err := process.Command("printf", "hello").ShadowPrint().Run()
if err != nil {
	return err
}
fmt.Println(result.Stdout)
// hello
```

### <a id="withmask"></a>WithMask

WithMask applies a masker to the shadow-printed command string.

```go
mask := func(command string) string { return strings.ReplaceAll(command, "secret", "***") }
result, err := process.Command("printf", "secret").ShadowPrint(process.WithMask(mask)).Run()
if err != nil {
	return err
}
fmt.Println(result.OK())
// true
```

### <a id="shadowoff"></a>ShadowOff

ShadowOff disables shadow printing for this command chain, preserving configuration.

```go
result, err := process.Command("printf", "hello").ShadowPrint().ShadowOff().Run()
if err != nil {
	return err
}
fmt.Println(result.Stdout)
// hello
```

### <a id="shadowon"></a>ShadowOn

ShadowOn enables shadow printing using the previously configured options.

```go
cmd := process.Command("printf", "hello").ShadowPrint(process.WithPrefix("build"))
cmd.ShadowOff()
result, err := cmd.ShadowOn().Run()
if err != nil {
	return err
}
fmt.Println(result.Stdout)
// hello
```

### <a id="withformatter"></a>WithFormatter

WithFormatter sets a formatter for ShadowPrint output.

```go
formatter := func(event process.ShadowEvent) string {
	return fmt.Sprintf("%s: %s", event.Phase, event.Command)
}
result, err := process.Command("printf", "hello").ShadowPrint(process.WithFormatter(formatter)).Run()
if err != nil {
	return err
}
fmt.Println(result.Stdout)
// hello
```

### <a id="withprefix"></a>WithPrefix

WithPrefix sets the shadow print prefix.

```go
result, err := process.Command("printf", "hello").ShadowPrint(process.WithPrefix("build")).Run()
if err != nil {
	return err
}
fmt.Println(result.Stdout)
// hello
```

## Arguments

### <a id="arg"></a>Arg

Arg appends arguments to the command.

```go
cmd := process.Command("printf").Arg("hello")
out, err := cmd.Output()
if err != nil {
	return err
}
fmt.Print(out)
// hello
```

## Debugging

### <a id="args"></a>Args

Args returns the argv slice used for execution.

```go
cmd := process.Command("go", "env", "GOOS")
fmt.Println(strings.Join(cmd.Args(), " "))
// go env GOOS
```

### <a id="shellescaped"></a>ShellEscaped

ShellEscaped returns a shell-escaped string for logging only.

```go
cmd := process.Command("echo", "hello world", "it's")
fmt.Println(cmd.ShellEscaped())
// echo 'hello world' "it's"
```

### <a id="string"></a>String

String returns a human-readable representation of the command.

```go
cmd := process.Command("echo", "hello world", "it's")
fmt.Println(cmd.String())
// echo "hello world" it's
```

## Errors

### <a id="error"></a>Error

Error returns the wrapped error message when available.

```go
err := process.ErrExec{Err: fmt.Errorf("boom")}
fmt.Println(err.Error())
// boom
```

### <a id="exiterror.error"></a>ExitError.Error

Error reports the exit status without including potentially sensitive output.

```go
err := process.ExitError{Result: process.Result{ExitCode: 7}}
fmt.Println(err.Error())
// process: command exited with status 7
```

### <a id="timeouterror.error"></a>TimeoutError.Error

Error distinguishes inactivity from an elapsed total deadline.

```go
err := process.TimeoutError{Idle: true}
fmt.Println(err.Error())
// process: idle timeout exceeded
```

### <a id="timeouterror.unwrap"></a>TimeoutError.Unwrap

Unwrap preserves deadline classification and any execution failures collected before cancellation.

```go
err := process.TimeoutError{}
fmt.Println(errors.Is(err.Unwrap(), context.DeadlineExceeded))
// true
```

### <a id="unwrap"></a>Unwrap

Unwrap exposes the underlying error.

```go
err := process.ErrExec{Err: fmt.Errorf("boom")}
fmt.Println(err.Unwrap() != nil)
// true
```

## WorkingDir

### <a id="cmd.dir"></a>Cmd.Dir

Dir sets the working directory.

```go
dir, err := filepath.EvalSymlinks(os.TempDir())
if err != nil {
	return err
}
out, err := process.Command("pwd").Dir(dir).OutputTrimmed()
if err != nil {
	return err
}
fmt.Println(out == dir)
// true
```
<!-- api:embed:end -->

## Development

```sh
make test          # Run library, generator, and example tests.
make vet           # Check all three Go modules.
make test-examples # Execute examples and check their output.
make test-race     # Check library tests for data races.
make generate   # Regenerate examples and the API reference from GoDoc.
```

The example suite executes every program and checks its output on Unix. Windows runs the portable Go-command examples and compiles the Unix-specific programs.

Edit the GoDoc examples or the tested fake example before regenerating. The `docs` and `examples` modules keep tooling out of the library's module download. Use `make help` for more commands.

For an existing application, see the [migration guide](docs/migration/from-execx.md).

Licensed under the [MIT License](LICENSE).
