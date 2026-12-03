package process

import (
	"context"
	"testing"
	"time"
)

// TestStarterAdapterPreservesNativeStartup keeps the interface bridge consistent with concrete execution.
func TestStarterAdapterPreservesNativeStartup(t *testing.T) {
	ctx := context.Background()
	starter := Timeout(5 * time.Second).Starter()
	childHandle, err := starter.Start(ctx, "go", "version")
	if err != nil {
		t.Fatal(err)
	}
	<-childHandle.Done()
	if res, err := childHandle.Wait(); err != nil || !res.OK() {
		t.Fatalf("adapter: %+v %v", res, err)
	}
	if child, err := starter.Start(ctx, "process-facade-not-installed"); err == nil || child != nil {
		t.Fatal("startup failure hidden")
	}
}
