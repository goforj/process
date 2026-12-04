package process

import (
	"bytes"
	"context"
	"io"
	"sync"
	"testing"
)

// BenchmarkStreamOutput measures real stdout/stderr capture and bounded observation costs.
func BenchmarkStreamOutput(b *testing.B) {
	for _, mode := range []string{"capture", "discard", "observe", "limit"} {
		b.Run(mode, func(b *testing.B) {
			b.ReportAllocs()
			size := int64(2 << 20)
			if mode == "limit" {
				size = 64 << 10
			}
			b.SetBytes(size)
			for b.Loop() {
				cmd := helperCommand("stream")
				switch mode {
				case "discard":
					cmd.DisableBuffering().StdoutWriter(io.Discard).StderrWriter(io.Discard)
				case "observe":
					cmd.DisableBuffering().ObserveOutput(64 << 10)
				case "limit":
					cmd.OutputLimit(64 << 10)
				}
				_, err := cmd.Run()
				if mode != "limit" && err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// FuzzLineWriterChunkBoundaries checks callback and limit outcomes independent of write splitting.
func FuzzLineWriterChunkBoundaries(f *testing.F) {
	f.Add("alpha\r\nbeta\nlast", uint8(3), uint16(8))
	f.Add("", uint8(1), uint16(0))
	f.Add("\n\r\n\x00", uint8(2), uint16(1))
	f.Fuzz(func(t *testing.T, data string, width uint8, budget uint16) {
		if len(data) > 64<<10 {
			t.Skip()
		}
		run := func(size int) (string, bool) {
			var lines bytes.Buffer
			line := &lineWriter{limit: int64(budget), onLine: func(s string) { lines.WriteString(s); lines.WriteByte('\n') }}
			failed := false
			for start := 0; start < len(data); start += size {
				end := min(len(data), start+size)
				if _, err := line.Write([]byte(data[start:end])); err != nil {
					failed = true
					break
				}
			}
			line.Flush()
			return lines.String(), failed
		}
		whole, failed := run(max(1, len(data)))
		split, splitFailed := run(int(width) + 1)
		if whole != split || failed != splitFailed {
			t.Fatalf("chunk-sensitive callbacks: %q/%v vs %q/%v", whole, failed, split, splitFailed)
		}
	})
}

// FuzzTotalOutputBudget checks accepted bytes and cancellation across arbitrary chunk boundaries.
func FuzzTotalOutputBudget(f *testing.F) {
	f.Add("abcdefgh", uint8(3), uint16(4))
	f.Add("", uint8(0), uint16(0))
	f.Fuzz(func(t *testing.T, data string, width uint8, budget uint16) {
		if len(data) > 64<<10 {
			t.Skip()
		}
		ctx, cancel := context.WithCancelCause(context.Background())
		defer cancel(nil)
		var output bytes.Buffer
		st := &stage{outputContext: ctx, outputLimit: int64(budget), stopOutput: cancel}
		writer := &synchronizedWriter{mu: new(sync.Mutex), writer: &output, stage: st}
		size := int(width) + 1
		for start := 0; start < len(data); start += size {
			if _, err := writer.Write([]byte(data[start:min(len(data), start+size)])); err != nil {
				break
			}
		}
		expected := data
		if budget > 0 && len(data) > int(budget) {
			expected = data[:budget]
		}
		if output.String() != expected {
			t.Fatalf("accepted %d bytes, want %d", output.Len(), len(expected))
		}
	})
}
