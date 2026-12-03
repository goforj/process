package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// WithoutInheritingEnv returns a Runner that starts with an empty environment.
	// Explicit Env settings are retained. Executable lookup still uses the parent's
	// PATH, as with os/exec; use an absolute program path to control lookup.

	// Example: withoutinheritingenv with a runner
	result, err := process.NewRunner().WithoutInheritingEnv().Env("MODE", "test").
		Run(context.Background(), "env")
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.TrimSpace(result.Stdout))
	// Output:
	// MODE=test
}
