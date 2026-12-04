package process

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// partialInput returns its remaining bytes together with the source's failure.
type partialInput struct {
	data   string
	err    error
	failed chan struct{}
}

// Read signals the failure after supplying any accepted prefix.
func (r *partialInput) Read(p []byte) (int, error) {
	n := copy(p, r.data)
	r.data = r.data[n:]
	if r.data != "" {
		return n, nil
	}
	if r.failed != nil {
		close(r.failed)
		r.failed = nil
	}
	return n, r.err
}

// TestInputFailureWithExit preserves both the input cause and the child's distinct exit status.
func TestInputFailureWithExit(t *testing.T) {
	for _, code := range []int{0, 7} {
		for _, text := range []string{"", "partial input"} {
			t.Run(strconv.Itoa(code)+"/"+strconv.Itoa(len(text)), func(t *testing.T) {
				failure := errors.New("input unavailable")
				result, err := helperCommand("input-exit", strconv.Itoa(code)).StdinReader(&partialInput{data: text, err: failure}).Run()
				if !errors.Is(err, failure) || result.Err != err || result.ExitCode != code || result.Stdout != text {
					t.Fatal(result, err)
				}
			})
		}
	}
}

// TestInputFailureWithCancellation retains source failures when execution ends independently.
func TestInputFailureWithCancellation(t *testing.T) {
	for _, deadline := range []bool{false, true} {
		t.Run(strconv.FormatBool(deadline), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			failure := errors.New("input unavailable")
			failed := make(chan struct{})
			cmd := helperCommand("input-hold").WithContext(ctx).ObserveOutput(4096).StdinReader(&partialInput{data: "partial", err: failure, failed: failed})
			if deadline {
				cmd.WithTimeout(2 * time.Second)
			}
			child := cmd.Start()
			select {
			case <-failed:
			case <-ctx.Done():
				t.Fatal("input was never read")
			}
			if err := child.WaitForOutput(ctx, "partial"); err != nil {
				t.Fatal(err)
			}
			if !deadline {
				cancel()
			}
			result, err := child.Wait()
			cause := context.Canceled
			if deadline {
				cause = context.DeadlineExceeded
			}
			if !errors.Is(err, failure) || !errors.Is(err, cause) || result.Err != err || result.Stdout != "partial" {
				t.Fatal(result, err)
			}
		})
	}
}

// TestInputReaderContract keeps EOF and native files distinct from source failures.
func TestInputReaderContract(t *testing.T) {
	st := new(stage)
	r := &inputReader{source: strings.NewReader("input"), stage: st}
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "input" || st.inputErr != nil {
		t.Fatal(string(got), err, st.inputErr)
	}
	long := &partialInput{data: "longer than the read buffer", err: io.EOF}
	if _, err := io.ReadAll(&inputReader{source: long, stage: st}); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 1)
	if n, err := (&partialInput{data: "two", err: io.EOF}).Read(buf); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	file, err := os.CreateTemp(t.TempDir(), "input")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	for _, source := range []io.Reader{nil, file, strings.NewReader("input"), bytes.NewReader([]byte("input")), bytes.NewBufferString("input")} {
		pipe := helperCommand("cat").StdinReader(source).newPipeline(false, nil)
		if pipe.stages[0].cmd.Stdin != source {
			t.Fatalf("%T lost its native input optimization", source)
		}
	}
	// A child that does not consume all input should retain ordinary pipe semantics.
	result, err := helperCommand("first-byte").StdinReader(struct{ io.Reader }{strings.NewReader(strings.Repeat("x", 1<<20))}).Run()
	if err != nil || result.Stdout != "x" {
		t.Fatal(result, err)
	}
}

// TestInputFailureWithLimits retains earlier source diagnostics when output later exceeds its budget.
func TestInputFailureWithLimits(t *testing.T) {
	failure := errors.New("input unavailable")
	_, err := helperCommand("after-input").StdinReader(&partialInput{err: failure}).OutputLimit(2).Run()
	var limit *OutputLimitError
	if !errors.Is(err, failure) || !errors.As(err, &limit) {
		t.Fatal(err)
	}
}
