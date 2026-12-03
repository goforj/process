package process

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"
)

// TestPackageEntrypoints keeps ordinary execution independent of shared mutable defaults.
func TestPackageEntrypoints(t *testing.T) {
	ctx := context.Background()
	var out bytes.Buffer
	runners := []Runner{
		Dir(os.TempDir()), Env("GOTOOLCHAIN", "local"), UnsetEnv("PROCESS_FACADE_UNUSED"),
		WithoutInheritingEnv().Env("PATH", os.Getenv("PATH")), Timeout(5 * time.Second), IdleTimeout(5 * time.Second),
		WaitDelay(time.Second), Input("input"), Stdout(&out), Stderr(&out), DisableBuffering(), CheckExit(), WithProcessTree(), OutputLimit(1024),
	}
	for _, runner := range runners {
		res, err := runner.Run(ctx, "go", "version")
		if err != nil || !res.OK() {
			t.Fatalf("facade: %+v %v", res, err)
		}
	}
	if res, err := Run(ctx, "go", "version"); err != nil || !res.OK() {
		t.Fatalf("default Run: %+v %v", res, err)
	}
	child, err := Start(ctx, "go", "version")
	if err != nil {
		t.Fatal(err)
	}
	if res, err := child.Wait(); err != nil || !res.OK() {
		t.Fatalf("default Start: %+v %v", res, err)
	}
	configured := Env("PROCESS_FACADE_ISOLATION", "configured")
	if len((Runner{}).env) != 0 || configured.env["PROCESS_FACADE_ISOLATION"] != "configured" {
		t.Fatal("facade mutated defaults")
	}

}
