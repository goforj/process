//go:build !unix

package processtest

import "goforj.dev/process"

// terminatedResult preserves platforms without Unix termination signals.
func terminatedResult() process.Result { return process.Result{ExitCode: -1} }

// gracefulStop follows the native platform shutdown policy.
const gracefulStop = false
