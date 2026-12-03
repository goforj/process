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
	// StdinFile sets stdin from a file.

	// Example: stdin file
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
	// Output:
	// hello
	return nil
}
