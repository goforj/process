//go:build !unix

package processtest

import "github.com/goforj/process"

// terminatedResult preserves platforms without Unix termination signals.
func terminatedResult() process.Result { return process.Result{ExitCode: -1} }

// gracefulStop follows the native platform shutdown policy.
const gracefulStop = false
