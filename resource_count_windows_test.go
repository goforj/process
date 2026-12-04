//go:build windows

package process

import (
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// resourceCount observes job, thread, and process handles after joined shutdown.
func resourceCount(t *testing.T) int {
	t.Helper()
	var count uint32
	api := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetProcessHandleCount")
	ok, _, err := api.Call(uintptr(windows.CurrentProcess()), uintptr(unsafe.Pointer(&count)))
	if ok == 0 {
		t.Fatal(err)
	}
	return int(count)
}
