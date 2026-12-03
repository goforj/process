package main

import (
	"fmt"
	"github.com/goforj/process"
	"strings"
)

// main keeps the decode example executable so decoder API drift fails during compilation.
func main() {
	// Decode configures a custom decoder for this command.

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
	_ = process.Command("printf", "name=gopher").
		Decode(decoder).
		Into(&out)
	fmt.Println(out.Name)
	// #string gopher
}
