package main

import (
	"fmt"
	"github.com/goforj/process"
	"strings"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// ShadowPrint configures shadow printing for this command chain.

	// Example: shadow print
	_, _ = process.Command("bash", "-c", `echo "hello world"`).
		ShadowPrint().
		OnStdout(func(line string) { fmt.Println(line) }).
		Run()
	// process > bash -c 'echo "hello world"'
	//
	// hello world
	//
	// process > bash -c 'echo "hello world"' (1ms)

	// Example: shadow print options
	mask := func(cmd string) string {
		return strings.ReplaceAll(cmd, "token", "***")
	}
	formatter := func(ev process.ShadowEvent) string {
		return fmt.Sprintf("shadow: %s %s", ev.Phase, ev.Command)
	}
	_, _ = process.Command("bash", "-c", `echo "hello world"`).
		ShadowPrint(
			process.WithPrefix("process"),
			process.WithMask(mask),
			process.WithFormatter(formatter),
		).
		OnStdout(func(line string) { fmt.Println(line) }).
		Run()
	// shadow: before bash -c 'echo "hello world"'
	// hello world
	// shadow: after bash -c 'echo "hello world"'
}
