package process

import "io"

// inputReader retains source failures separately from os/exec's preferred exit error.
// Its error is read only after Wait has synchronized the input-copy goroutine.
type inputReader struct {
	source io.Reader
	stage  *stage
}

// Read preserves accepted bytes and records errors that are not ordinary end of input.
func (r *inputReader) Read(p []byte) (int, error) {
	n, err := r.source.Read(p)
	if err != nil && err != io.EOF {
		r.stage.inputErr = err
	}
	return n, err
}
