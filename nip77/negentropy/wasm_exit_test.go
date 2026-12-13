//go:build js

package negentropy

import (
	"os"
	"testing"
	"time"
)

// TestMain drains the wasm runtime before exiting. The Go wasm scheduler arms
// an idle timeout; if the test binary exits first, wasm_exec.js later resumes
// the exited program from that timeout and wasmbrowsertest reports
// "Go program has already exited" even though every test passed.
func TestMain(m *testing.M) {
	code := m.Run()
	time.Sleep(50 * time.Millisecond)
	os.Exit(code)
}
