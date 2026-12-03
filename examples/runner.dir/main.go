package main

import (
	"context"
	"fmt"
	"os"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Dir returns a Runner using path as each child's working directory.

	// Example: dir with a runner
	result, err := process.NewRunner().Dir(os.TempDir()).Run(context.Background(), "go", "version")
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
