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

// ExampleFake_Start tests an application that starts work through an injected lifecycle contract.
func ExampleFake_Start() {
	launch := func(ctx context.Context, starter process.Starter) (process.Child, error) {
		return starter.Start(ctx, "importer", "--source", "products.csv")
	}
	var fake processtest.Fake
	child := new(processtest.Child)
	fake.QueueStart(child, nil)
	running, err := launch(context.Background(), &fake)
	if err != nil {
		fmt.Println(err)
		return
	}
	child.Complete(process.Result{Stdout: "imported 3 rows"})
	<-running.Done()
	result, err := running.Wait()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result.Stdout, fake.Calls()[0].Name)
	// Output:
	// imported 3 rows importer
}

// ExampleChild_Terminate stops fake background work without an installed worker binary.
func ExampleChild_Terminate() {
	var child processtest.Child
	if err := child.Terminate(); err != nil {
		fmt.Println(err)
		return
	}
	result, err := child.Wait()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result.ExitCode)
	// Output:
	// -1
}
