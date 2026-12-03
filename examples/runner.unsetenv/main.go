package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// UnsetEnv returns a Runner that removes key from each child's environment.

	// Example: unsetenv with a runner
	result, err := process.NewRunner().Env("EXAMPLE_TOKEN", "test").UnsetEnv("EXAMPLE_TOKEN").
		Run(context.Background(), "env")
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Contains(result.Stdout, "EXAMPLE_TOKEN="))
	// Output:
	// false
}
