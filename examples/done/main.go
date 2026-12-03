package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Done returns a channel that closes after all pipeline stages exit and their
	// output is collected. Wait can then retrieve the immutable result without blocking.

	// Example: wait for completion
	proc := process.Command("go", "env", "GOOS").Start()
	<-proc.Done()
	result, err := proc.Wait()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
