package main

import (
	"context"
	"fmt"
	"os"

	"goforj.dev/process"
)

// main reports failures after the workflow has released its resources.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run keeps deferred cleanup effective before main chooses an exit status.
func run() error {
	// StreamJSON starts the command on iteration and decodes successive JSON values
	// from the last stage's stdout. A JSON array is one value. Each iteration starts
	// a new execution. Output is not retained in Result. A nonzero selected exit
	// status yields an ExitError after any complete records. Breaking the loop
	// cancels and waits for the pipeline. Use WithProcessTree for descendants.

	// Example: consume two JSON records
	type User struct{ Name string }
	cmd := process.Command("printf", "%s\n", `{"Name":"Alice"}`, `{"Name":"Bob"}`)
	for user, err := range cmd.StreamJSON[User](context.Background()) {
		if err != nil {
			return err
		}
		fmt.Println(user.Name)
		// Output:
		// Alice
		// Bob
	}
	return nil
}
