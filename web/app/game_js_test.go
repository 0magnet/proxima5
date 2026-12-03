//go:build js && wasm

package app

import (
	"bytes"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

type safeBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *safeBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *safeBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// The game gave a nil dereference in the browser when its screen was never
// initialized, so this runs it the way the applet does and quits it.
func TestGameRunsAndQuits(t *testing.T) {
	pr, pw := io.Pipe()
	out := &safeBuf{}
	done := make(chan error, 1)
	go func() { done <- play(&shellTty{in: pr, out: out}) }()
	go func() {
		for _, k := range []string{"\r", " ", "\x1b[C", " ", "\x1b"} {
			time.Sleep(300 * time.Millisecond)
			pw.Write([]byte(k)) //nolint:errcheck,gosec // the reader may be gone
		}
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("game did not exit on Esc")
	}
	if s := out.String(); len(s) < 5000 || !strings.Contains(s, "\x1b[?1049h") {
		t.Errorf("game drew little: %d bytes", len(s))
	}
}
