package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Env returns a Runner with one environment override. An empty value sets an
	// empty variable; use UnsetEnv to remove a variable from the child environment.

	// Example: env with a runner
	result, err := process.NewRunner().Env("MODE", "production").Run(context.Background(), "env")
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Contains(result.Stdout, "MODE=production"))
	// Output:
	// true
}
