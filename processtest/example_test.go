package processtest_test

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/goforj/process"
	"github.com/goforj/process/processtest"
)

// ExampleFake shows an application dependency with queued responses and recorded calls.
func ExampleFake() {
	status := func(ctx context.Context, commands process.Executor) (string, error) {
		result, err := commands.Run(ctx, "git", "status", "--short")
		if err != nil {
			return "", err
		}
		if err := result.EnsureSuccessful(); err != nil {
			return "", err
		}
		return strings.TrimSpace(result.Stdout), nil
	}
	var fake processtest.Fake
	fake.Queue(process.Result{Stdout: " M README.md\n"})
	output, err := status(context.Background(), &fake)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(output)

	call := fake.Calls()[0]
	fmt.Println(call.Name, strings.Join(call.Args, " "))

	_, err = fake.Run(context.Background(), "unexpected-command")
	fmt.Println(errors.Is(err, processtest.ErrUnexpectedCommand))
	// Output:
	// M README.md
	// git status --short
	// true
}
