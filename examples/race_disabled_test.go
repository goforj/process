//go:build !race

package examples

// raceEnabled keeps ordinary example builds independent of race-only toolchain requirements.
const raceEnabled = false
