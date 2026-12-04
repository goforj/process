package process

import (
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// BenchmarkStreamingHeap samples host heap growth for the same 32 MiB source.
// Sampling and forced GC make elapsed time unsuitable for throughput comparisons.
func BenchmarkStreamingHeap(b *testing.B) {
	for _, mode := range []string{"capture", "discard", "observe", "limit", "line-limit"} {
		b.Run(mode, func(b *testing.B) {
			var maximumPeak, maximumRetained uint64
			for b.Loop() {
				cmd := helperCommand("stream", "512")
				switch mode {
				case "discard":
					cmd.DisableBuffering()
				case "observe":
					cmd.DisableBuffering().ObserveOutput(64 << 10)
				case "limit":
					cmd.OutputLimit(64 << 10)
				case "line-limit":
					cmd.DisableBuffering().LineLimit(64 << 10).OnStdout(func(string) {})
				}
				peak, retained, err := sampleStreamingHeap(cmd)
				if mode == "limit" || mode == "line-limit" {
					var limit *OutputLimitError
					if !errors.As(err, &limit) {
						b.Fatalf("expected output limit, got %v", err)
					}
				} else if err != nil {
					b.Fatal(err)
				}
				maximumPeak = max(maximumPeak, peak)
				maximumRetained = max(maximumRetained, retained)
			}
			b.ReportMetric(float64(maximumPeak), "sampled-peak-heap-B")
			b.ReportMetric(float64(maximumRetained), "retained-heap-B")
		})
	}
}

// sampleStreamingHeap keeps the background handle alive through the retained-memory sample.
// This includes captured results and observation history, but not the child process's heap.
func sampleStreamingHeap(cmd *Cmd) (uint64, uint64, error) {
	runtime.GC()
	var baseline, retained runtime.MemStats
	runtime.ReadMemStats(&baseline)
	var peak atomic.Uint64
	peak.Store(baseline.HeapAlloc)
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(100 * time.Microsecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				recordHeapPeak(&peak)
			case <-stop:
				return
			}
		}
	}()
	child := cmd.Start()
	_, err := child.Wait()
	recordHeapPeak(&peak)
	close(stop)
	<-done
	runtime.GC()
	runtime.ReadMemStats(&retained)
	runtime.KeepAlive(child)
	peakGrowth := peak.Load() - baseline.HeapAlloc
	var retainedGrowth uint64
	if retained.HeapAlloc > baseline.HeapAlloc {
		retainedGrowth = retained.HeapAlloc - baseline.HeapAlloc
	}
	return peakGrowth, retainedGrowth, err
}

// recordHeapPeak records a sampled maximum without retaining the measured heap itself.
func recordHeapPeak(peak *atomic.Uint64) {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	for previous := peak.Load(); stats.HeapAlloc > previous; previous = peak.Load() {
		if peak.CompareAndSwap(previous, stats.HeapAlloc) {
			return
		}
	}
}
