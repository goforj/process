// Command configuredimport validates product data with settings that application tests can inspect.
package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/goforj/process"
)

// executorFactory lets the application choose per-request settings before execution is substituted in tests.
type executorFactory func(process.Runner) process.Executor

// main keeps the disposable validator in this executable so the example needs no external tools.
func main() {
	if len(os.Args) == 2 && os.Args[1] == "--validate" {
		if err := validateInput(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run supplies a native executor while leaving policy decisions in the application.
func run() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	directory, err := os.MkdirTemp("", "process-import-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	native := func(runner process.Runner) process.Executor { return runner }
	output, err := validateProducts(ctx, native, executable, directory, "name,price\nCoffee,12\nTea,8\n")
	if err != nil {
		return err
	}
	fmt.Println(output)
	// Output:
	// validated 2 products
	return nil
}

// validateProducts keeps request-specific input and execution policy visible at the injection boundary.
func validateProducts(ctx context.Context, executors executorFactory, executable, directory, input string) (string, error) {
	runner := process.Dir(directory).Env("MODE", "validate").Input(input).
		Timeout(30 * time.Second).OutputLimit(4096).CheckExit()
	result, err := executors(runner).Run(ctx, executable, "--validate")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Stdout), nil
}

// validateInput checks that both the configured environment and input reached the real child.
func validateInput() error {
	if os.Getenv("MODE") != "validate" {
		return fmt.Errorf("validator requires MODE=validate")
	}
	reader := csv.NewReader(os.Stdin)
	if _, err := reader.Read(); err != nil {
		return err
	}
	count := 0
	for {
		_, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		count++
	}
	fmt.Printf("validated %d products\n", count)
	return nil
}
