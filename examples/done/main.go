package main

import (
	"fmt"
	"os"

	"github.com/goforj/process"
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
	// Done returns a channel that closes after all pipeline stages exit and their
	// output is collected. Wait can then retrieve the immutable result without blocking.

	// Example: wait for completion
	proc := process.Command("go", "env", "GOOS").Start()
	<-proc.Done()
	result, err := proc.Wait()
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
