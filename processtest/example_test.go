package processtest_test

import (
	"context"
	"fmt"

	"github.com/goforj/process"
	"github.com/goforj/process/processtest"
)

// ExampleFake demonstrates the same application dependency with scoped test results.
func ExampleFake() {
	var fake processtest.Fake
	fake.Queue(process.Result{Stdout: "clean\n"})
	var executor process.Executor = &fake
	result, err := executor.Run(context.Background(), "git", "status", "--short")
	if err != nil {
		panic(err)
	}
	fmt.Print(result.Stdout)
	fmt.Println(fake.Calls()[0].Name)
	// Output:
	// clean
	// git
}
