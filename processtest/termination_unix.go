//go:build unix

package processtest

import (
	"os"

	"goforj.dev/process"
)

// terminatedResult mirrors immediate native Unix termination.
func terminatedResult() process.Result { return (process.Result{ExitCode: -1}).WithSignal(os.Kill) }

// gracefulStop follows the native platform shutdown policy.
const gracefulStop = true
