package processtest

import (
	"slices"

	"github.com/goforj/process"
)

// commandResponses keeps command-specific scripts separate from global FIFO responses.
type commandResponses struct {
	name       string
	args       []string
	results    []process.Result
	starts     []startResponse
	runMatch   bool
	startMatch bool
}

// Respond queues results for an exact executable and argument list. Matching takes
// priority over Queue. An exhausted matching script rejects further calls.
func (f *Fake) Respond(name string, args []string, results ...process.Result) {
	f.mu.Lock()
	defer f.mu.Unlock()
	script := f.commandLocked(name, args)
	script.runMatch = true
	script.results = append(script.results, results...)
}

// RespondStart queues a background response for an exact executable and arguments.
// Its queue is independent of Respond and takes priority over QueueStart.
func (f *Fake) RespondStart(name string, args []string, child *Child, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	script := f.commandLocked(name, args)
	script.startMatch = true
	script.starts = append(script.starts, startResponse{child: child, err: err})
}

// commandLocked owns matcher arguments while the fake's mutex is held.
func (f *Fake) commandLocked(name string, args []string) *commandResponses {
	for i := range f.commands {
		if f.commands[i].name == name && slices.Equal(f.commands[i].args, args) {
			return &f.commands[i]
		}
	}
	f.commands = append(f.commands, commandResponses{name: name, args: slices.Clone(args)})
	return &f.commands[len(f.commands)-1]
}

// runResponseLocked consumes matching commands before the compatibility FIFO queue.
func (f *Fake) runResponseLocked(name string, args []string) process.Result {
	for i := range f.commands {
		script := &f.commands[i]
		if script.runMatch && script.name == name && slices.Equal(script.args, args) {
			if len(script.results) == 0 {
				return process.Result{ExitCode: -1, Err: ErrUnexpectedCommand}
			}
			result := script.results[0]
			script.results[0] = process.Result{}
			script.results = script.results[1:]
			return result
		}
	}
	if len(f.responses) == 0 {
		return process.Result{ExitCode: -1, Err: ErrUnexpectedCommand}
	}
	result := f.responses[0]
	f.responses[0] = process.Result{}
	f.responses = f.responses[1:]
	return result
}

// startResponseLocked consumes exact startup scripts without depending on scheduling.
func (f *Fake) startResponseLocked(name string, args []string) startResponse {
	for i := range f.commands {
		script := &f.commands[i]
		if script.startMatch && script.name == name && slices.Equal(script.args, args) {
			if len(script.starts) == 0 {
				return startResponse{err: ErrUnexpectedCommand}
			}
			response := script.starts[0]
			script.starts[0] = startResponse{}
			script.starts = script.starts[1:]
			return response
		}
	}
	if len(f.starts) == 0 {
		return startResponse{err: ErrUnexpectedCommand}
	}
	response := f.starts[0]
	f.starts[0] = startResponse{}
	f.starts = f.starts[1:]
	return response
}
