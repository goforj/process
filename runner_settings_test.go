package process

import (
	"bytes"
	"reflect"
	"testing"
	"time"
)

// TestRunnerSettingsOwnership verifies complete policy inspection without exposing inherited secrets or mutable maps.
func TestRunnerSettingsOwnership(t *testing.T) {
	t.Setenv("PROCESS_SETTINGS_PARENT_SECRET", "private")
	var stdout, stderr bytes.Buffer
	runner := Dir("imports").Env("MODE", "validate").UnsetEnv("ZZZ").UnsetEnv("AAA").
		WithoutInheritingEnv().Timeout(time.Minute).IdleTimeout(time.Second).WaitDelay(2 * time.Second).
		Input("products").Stdout(&stdout).Stderr(&stderr).DisableBuffering().CheckExit().
		WithProcessTree().ObserveOutput(128).OutputLimit(1024)
	got := runner.Settings()
	want := Settings{
		Dir: "imports", Env: map[string]string{"MODE": "validate"}, UnsetEnv: []string{"AAA", "ZZZ"},
		Timeout: time.Minute, IdleTimeout: time.Second, WaitDelay: 2 * time.Second,
		Input: "products", Stdout: &stdout, Stderr: &stderr, DisableBuffering: true, CheckExit: true,
		ProcessTree: true, ObserveOutput: 128, OutputLimit: 1024,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("settings mismatch: %+v", got)
	}
	got.Env["MODE"] = "changed"
	got.UnsetEnv[0] = "changed"
	if !reflect.DeepEqual(runner.Settings(), want) {
		t.Fatal("snapshot mutation changed runner configuration")
	}
	derived := runner.Env("MODE", "derived").UnsetEnv("OTHER")
	if !reflect.DeepEqual(runner.Settings(), want) || derived.Settings().Env["MODE"] != "derived" {
		t.Fatal("derived runner changed earlier snapshots")
	}
	defaults := (Runner{}).Settings()
	if !defaults.InheritEnv || len(defaults.Env) != 0 || len(defaults.UnsetEnv) != 0 || defaults.Input != "" {
		t.Fatalf("default settings exposed inherited state: %+v", defaults)
	}
}
