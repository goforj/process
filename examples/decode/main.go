package main

import (
	"fmt"
	"os"
	"strings"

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
	// Decode configures a custom decoder for this command.
	// Decoding reads from stdout by default; use FromStdout, FromStderr, or FromCombined to select a source.

	// Example: decode custom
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
	// Output:
	// gopher
	return nil
}
