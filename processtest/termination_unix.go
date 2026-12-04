//go:build unix

package processtest

import (
	"os"

	"github.com/goforj/process"
)

// terminatedResult mirrors immediate native Unix termination.
func terminatedResult() process.Result { return (process.Result{ExitCode: -1}).WithSignal(os.Kill) }
