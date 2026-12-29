package process

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type stage struct {
	index         int
	context       context.Context
	cancel        context.CancelFunc
	contextErr    error
	contextCause  error
	output        *outputBuffer
	outputFailure *OutputLimitError
	outputLimit   int64
	outputContext context.Context
	outputBytes   int64
	stopOutput    func(error)
	tree          processTree
	treeErr       error
	cmd           *exec.Cmd
	def           *Cmd
	stdoutBuf     bytes.Buffer
	stderrBuf     bytes.Buffer
	combinedBuf   synchronizedBuffer
	startErr      error
	setupErr      error
	waitErr       error
	inputErr      error
	outputErr     error
	streamErrors  [3]error
	startTime     time.Time
	endTime       time.Time
	pipeReader    *io.PipeReader
	pipeWriter    *io.PipeWriter
	ptyMaster     *os.File
	ptySlave      *os.File
	ptyWriter     io.Writer
	ptyDone       chan error
	flushOutput   []func()
}

type pipeline struct {
	output        *outputBuffer
	outputErr     error
	stages        []*stage
	withCombined  bool
	checkExit     bool
	outputMu      sync.Mutex
	startErr      error
	outputOnce    sync.Once
	outputCancels []context.CancelCauseFunc
}

// newPipeline materializes fresh exec.Cmd values so a configured command can be inspected before execution.
func (c *Cmd) newPipeline(withCombined bool, shadow *shadowContext) *pipeline {
	stages := c.pipelineStages()
	pipe := &pipeline{
		stages:       stages,
		withCombined: withCombined,
		checkExit:    c.rootCmd().checkExit,
		output:       newOutputBuffer(c.rootCmd().observeOutput),
	}
	limited := false
	for _, stage := range stages {
		limited = limited || stage.def.outputLimit > 0 || stage.def.lineLimit > 0
	}
	for index, stage := range stages {
		stage.index = index
		stage.output = pipe.output
		stage.startTime = time.Now()
		stage.outputLimit = stage.def.outputLimit
		stage.context, stage.cancel = stage.def.executionContext()
		if limited {
			ctx, cancel := context.WithCancelCause(stage.context)
			stage.outputContext = ctx
			stage.stopOutput = pipe.stopForOutput
			pipe.outputCancels = append(pipe.outputCancels, cancel)
			stage.cmd = stage.def.execCmdContext(ctx)
		} else {
			stage.cmd = stage.def.execCmdContext(stage.context)
		}
		if stage.def.rootCmd().processTree {
			stage.tree, stage.setupErr = newProcessTreeFunc(stage.cmd)
			if stage.setupErr != nil {
				continue
			}
		}
		if stage.def.rootCmd().usePTY {
			master, slave, err := openPTYFunc()
			if err != nil {
				stage.setupErr = err
				continue
			}
			stage.ptyMaster = master
			stage.ptySlave = slave
			var flush func()
			stage.ptyWriter, flush = stage.def.ptyWriterWithFlush(&stage.stdoutBuf, withCombined, &stage.combinedBuf, shadow)
			stage.ptyWriter = &synchronizedWriter{mu: &pipe.outputMu, writer: stage.ptyWriter, stage: stage, stream: TerminalStream}
			stage.addFlusher(flush)
			stage.cmd.Stdout = slave
			stage.cmd.Stderr = slave
		} else {
			stdoutWriter, stdoutFlush := stage.def.stdoutWriterWithFlush(&stage.stdoutBuf, withCombined, &stage.combinedBuf, shadow)
			stderrWriter, stderrFlush := stage.def.stderrWriterWithFlush(&stage.stderrBuf, withCombined, &stage.combinedBuf, shadow)
			stage.addFlusher(stdoutFlush)
			stage.addFlusher(stderrFlush)
			stage.cmd.Stdout = &synchronizedWriter{mu: &pipe.outputMu, writer: stdoutWriter, stage: stage, stream: StdoutStream}
			stage.cmd.Stderr = &synchronizedWriter{mu: &pipe.outputMu, writer: stderrWriter, stage: stage, stream: StderrStream}
		}
	}

	for i := range stages {
		if i == 0 {
			input := stages[i].def.stdin
			// Files and infallible memory readers retain native descriptor and WriterTo optimizations.
			switch input.(type) {
			case nil, *os.File, *strings.Reader, *bytes.Reader, *bytes.Buffer:
			default:
				input = &inputReader{source: input, stage: stages[i]}
			}
			stages[i].cmd.Stdin = input
			continue
		}
		reader, writer := io.Pipe()
		stages[i-1].pipeWriter = writer
		stages[i].pipeReader = reader
		stages[i].cmd.Stdin = reader
		stages[i-1].cmd.Stdout = io.MultiWriter(stages[i-1].cmd.Stdout, writer)
	}

	return pipe
}

// start launches every stage and aborts already-started work if the pipeline cannot be fully constructed.
func (p *pipeline) start() {
	for i, stg := range p.stages {
		if stg.setupErr != nil {
			stg.startErr = stg.setupErr
			p.abortStart(i, stg.setupErr)
			break
		}
		stg.startErr = stg.cmd.Start()
		if stg.startErr == nil && stg.tree != nil {
			if err := stg.tree.started(stg.cmd.Process); err != nil {
				_ = stg.tree.kill()
				_ = stg.cmd.Process.Kill()
				stg.treeErr = stg.tree.close()
				stg.tree = nil
				// Wait also joins the stdin and stdout copiers. Disconnect this
				// stage before waiting: upstream is not reaped yet and downstream
				// has not started reading.
				stg.closePipes(err)
				_ = stg.cmd.Wait()
				stg.startErr = err
				if contextErr := stg.context.Err(); contextErr != nil {
					stg.startErr = contextErr
				}
			}
		}
		if stg.startErr != nil {
			if stg.ptyMaster != nil {
				_ = stg.ptyMaster.Close()
			}
			if stg.ptySlave != nil {
				_ = stg.ptySlave.Close()
			}
			p.abortStart(i, stg.startErr)
			break
		}
		if stg.ptyMaster != nil {
			stg.ptyDone = make(chan error, 1)
			go func(st *stage) {
				_, err := io.Copy(st.ptyWriter, ptyOutputReader(st.ptyMaster))
				st.ptyDone <- err
				_ = st.ptyMaster.Close()
			}(stg)
			_ = stg.ptySlave.Close()
		}
	}
}

// processIDs snapshots assigned IDs before asynchronous waits can complete.
func (p *pipeline) processIDs() []int {
	var ids []int
	for _, stage := range p.stages {
		if stage.cmd.Process != nil {
			ids = append(ids, stage.cmd.Process.Pid)
		}
	}
	return ids
}

// closePipes unblocks both ends of a stage during partial startup.
func (stg *stage) closePipes(cause error) {
	if stg.pipeReader != nil {
		_ = stg.pipeReader.CloseWithError(cause)
	}
	if stg.pipeWriter != nil {
		_ = stg.pipeWriter.CloseWithError(cause)
	}
}

// abortStart releases pipeline pipes and processes because a partial pipeline cannot make progress safely.
func (p *pipeline) abortStart(failed int, cause error) {
	p.startErr = cause
	for i := failed + 1; i < len(p.stages); i++ {
		p.stages[i].startErr = cause
	}
	for _, stg := range p.stages {
		stg.closePipes(cause)
	}
	for i := 0; i < failed; i++ {
		if proc := p.stages[i].cmd.Process; proc != nil {
			if p.stages[i].tree != nil {
				_ = p.stages[i].tree.kill()
			} else {
				_ = proc.Kill()
			}
		}
	}
}

// wait reaps stages independently so an exited consumer can unblock its producer.
func (p *pipeline) wait() {
	defer p.output.Close()
	var waits sync.WaitGroup
	for _, stg := range p.stages {
		waits.Add(1)
		go func(stg *stage) {
			defer waits.Done()
			defer stg.finishContext()
			defer func() { stg.endTime = time.Now() }()
			defer func() {
				if stg.tree != nil {
					stg.treeErr = errors.Join(stg.treeErr, stg.tree.close())
				}
			}()
			defer func() {
				p.outputMu.Lock()
				defer p.outputMu.Unlock()
				stg.flush()
			}()
			if stg.startErr != nil {
				stg.outputFailure = stg.outputCause()
				if stg.pipeWriter != nil {
					_ = stg.pipeWriter.Close()
				}
				return
			}
			if stg.tree != nil {
				stg.treeErr = stg.tree.wait()
			}
			stg.waitErr = stg.cmd.Wait()
			if stg.ptyDone != nil {
				if err := <-stg.ptyDone; err != nil {
					stg.outputErr = err
				}
			}
			stg.outputFailure = stg.outputCause()
			if stg.pipeWriter != nil {
				_ = stg.pipeWriter.Close()
			}
			if stg.pipeReader != nil {
				_ = stg.pipeReader.Close()
			}
		}(stg)
	}
	waits.Wait()
	for _, cancel := range p.outputCancels {
		cancel(nil)
	}
}

// finishContext preserves the execution outcome before releasing its deadline timer.
func (s *stage) finishContext() {
	s.contextErr = s.context.Err()
	s.contextCause = context.Cause(s.context)
	if s.cancel != nil {
		s.cancel()
	}
}

// results snapshots stage outcomes after all output and process state has settled.
func (p *pipeline) results() []Result {
	results := make([]Result, 0, len(p.stages))
	for _, stage := range p.stages {
		results = append(results, stage.result())
	}
	return results
}

// primaryResult applies the selected pipeline policy without changing per-stage results.
func (p *pipeline) primaryResult(mode pipeMode) (Result, string) {
	primary, primaryIndex := p.selectedResult(p.results(), mode)
	combined := ""
	if p.withCombined {
		combined = p.stages[primaryIndex].combinedBuf.String()
	}
	return primary, combined
}

// selectedResult applies pipeline and checked-exit policy without recopying captured output.
func (p *pipeline) selectedResult(results []Result, mode pipeMode) (Result, int) {
	primaryIndex := len(results) - 1
	if p.startErr != nil {
		for i, res := range results {
			if res.Err != nil {
				primaryIndex = i
				break
			}
		}
	} else if mode == pipeStrict {
		for i, res := range results {
			if res.ExitCode != 0 || res.Err != nil {
				primaryIndex = i
				break
			}
		}
	}

	primary := results[primaryIndex]
	if mode == pipeBestEffort && primary.Err == nil {
		for _, res := range results {
			if res.Err != nil {
				primary.Err = res.Err
				break
			}
		}
	}

	if p.outputErr != nil && !errors.Is(primary.Err, p.outputErr) {
		primary.Err = ErrExec{Err: errors.Join(primary.Err, p.outputErr), ExitCode: primary.ExitCode, Signal: primary.signal, Stderr: primary.Stderr}
	}
	if p.checkExit {
		primary.Err = primary.EnsureSuccessful()
	}
	return primary, primaryIndex
}

// result translates os/exec state while preserving process's non-zero-exit-is-data contract.
func (s *stage) result() Result {
	res := Result{
		Stdout:   s.stdoutBuf.String(),
		Stderr:   s.stderrBuf.String(),
		ExitCode: -1,
		Duration: s.endTime.Sub(s.startTime),
	}
	if limit := s.outputFailure; limit != nil {
		if s.cmd.ProcessState != nil {
			res.ExitCode = s.cmd.ProcessState.ExitCode()
			res.signal = signalFromState(s.cmd.ProcessState)
		}
		cause := errors.Join(limit, s.inputErr, s.outputErr, s.treeErr)
		res.Err = ErrExec{Err: cause, ExitCode: res.ExitCode, Signal: res.signal, Stderr: res.Stderr}
		return res
	}
	if s.startErr != nil {
		startErr := s.startErr
		if errors.Is(startErr, context.Canceled) && s.contextCause == errIdleTimeout {
			startErr = context.DeadlineExceeded
		}
		res.Err = ErrExec{
			Err:      errors.Join(startErr, s.treeErr, s.inputErr, s.outputErr),
			ExitCode: -1,
			Stderr:   res.Stderr,
		}
		return res
	}
	if s.waitErr != nil {
		if errors.Is(s.waitErr, context.Canceled) || errors.Is(s.waitErr, context.DeadlineExceeded) {
			res.Err = s.waitErr
		}
		if res.Err == nil && s.contextErr != nil {
			res.Err = s.contextErr
		}
		// Idle expiry cancels internally but remains a deadline in the public error chain.
		if res.Err != nil && s.contextCause == errIdleTimeout {
			res.Err = context.DeadlineExceeded
		}
	}
	if s.cmd.ProcessState != nil {
		res.ExitCode = s.cmd.ProcessState.ExitCode()
		res.signal = signalFromState(s.cmd.ProcessState)
	}
	if s.treeErr != nil || s.inputErr != nil || s.outputErr != nil {
		res.Err = ErrExec{Err: errors.Join(res.Err, s.treeErr, s.inputErr, s.outputErr), ExitCode: res.ExitCode, Signal: res.signal, Stderr: res.Stderr}
	}
	if s.waitErr != nil && !errors.Is(s.waitErr, context.Canceled) && !errors.Is(s.waitErr, context.DeadlineExceeded) && !errors.Is(res.Err, s.waitErr) {
		var exitErr *exec.ExitError
		if !errors.As(s.waitErr, &exitErr) {
			res.Err = ErrExec{Err: errors.Join(res.Err, s.waitErr), ExitCode: res.ExitCode, Signal: res.signal, Stderr: res.Stderr}
		}
	}
	return res
}

// pipelineStages walks from the root because fluent calls may execute from any stage in a chain.
func (c *Cmd) pipelineStages() []*stage {
	root := c.rootCmd()
	stages := []*stage{}
	for current := root; current != nil; current = current.next {
		stages = append(stages, &stage{def: current})
	}
	return stages
}

// addFlusher retains only callbacks that have buffered-line state to drain.
func (s *stage) addFlusher(flush func()) {
	if flush != nil {
		s.flushOutput = append(s.flushOutput, flush)
	}
}

// flush delivers unterminated callback lines only after their output stream is closed.
func (s *stage) flush() {
	for _, flush := range s.flushOutput {
		flush()
	}
	s.flushOutput = nil
}

// synchronizedWriter serializes callbacks and caller-provided writers across an entire pipeline.
type synchronizedWriter struct {
	mu     *sync.Mutex
	writer io.Writer
	stage  *stage
	stream Stream
}

// Write preserves stream chunks while preventing concurrent callback or writer invocation.
func (w *synchronizedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if limit := w.stage.outputCause(); limit != nil {
		return 0, limit
	}
	var overflow error
	if limit := w.stage.outputLimit; limit > 0 && int64(len(p)) > limit-w.stage.outputBytes {
		p = p[:int(limit-w.stage.outputBytes)]
		overflow = &OutputLimitError{Limit: limit}
	}
	w.stage.outputBytes += int64(len(p))
	if w.stage.output != nil {
		w.stage.output.Append(OutputChunk{Stream: w.stream, Text: string(p), Stage: w.stage.index})
	}
	n, err := w.writer.Write(p)
	if overflow != nil {
		err = errors.Join(err, overflow)
	}
	if err != nil {
		w.stage.recordOutputError(w.stream, err)
		var limit *OutputLimitError
		if errors.As(err, &limit) && w.stage.stopOutput != nil {
			w.stage.stopOutput(err)
		}
	}
	return n, err
}

// recordOutputError retains the first failure per stream, bounding diagnostics independently of write count.
// The pipeline output mutex protects these fields until collection completes.
func (s *stage) recordOutputError(stream Stream, err error) {
	index := 0
	if stream == StderrStream {
		index = 1
	} else if stream == TerminalStream {
		index = 2
	}
	if s.streamErrors[index] != nil {
		return
	}
	s.streamErrors[index] = err
	if s.outputErr == nil {
		s.outputErr = err
	} else {
		s.outputErr = errors.Join(s.outputErr, err)
	}
}

// releaseCapture drops mutable backing arrays after immutable asynchronous results have been built.
// Process control retains stage handles, but no longer needs their collected byte buffers.
func (p *pipeline) releaseCapture() {
	for _, stage := range p.stages {
		stage.stdoutBuf = bytes.Buffer{}
		stage.stderrBuf = bytes.Buffer{}
		stage.combinedBuf.buf = bytes.Buffer{}
	}
}

// synchronizedBuffer retains the relative order of concurrently arriving stdout and stderr chunks.
type synchronizedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

// Write appends one complete stream chunk under the combined-output lock.
func (b *synchronizedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// String returns a detached combined-output string after execution has completed.
func (b *synchronizedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
