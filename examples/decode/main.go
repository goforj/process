package main

import (
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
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
		panic(err)
	}
	fmt.Println(out.Name)
	// Output:
	// gopher
}
