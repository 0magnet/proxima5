package app

import (
	"io"
	"sync"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/tty"

	"github.com/0magnet/xterm-go/vt"
)

// xtermGoBlack is what xterm-go draws palette color 0 as unless told otherwise
// (its default theme is the tango one, see colors.go in xterm-go).
const xtermGoBlack = 0x2e3436

// feed is a tty whose output goes to a terminal core, as the page's does, and
// whose input is whatever the test types.
type feed struct {
	mu   sync.Mutex
	term *vt.Terminal
	in   *io.PipeReader
}

func (f *feed) Start() error               { return nil }
func (f *feed) Stop() error                { return nil }
func (f *feed) Drain() error               { f.in.CloseWithError(io.EOF); return nil }
func (f *feed) Close() error               { return nil }
func (f *feed) NotifyResize(chan<- bool)   {}
func (f *feed) Read(p []byte) (int, error) { return f.in.Read(p) }
func (f *feed) WindowSize() (tty.WindowSize, error) {
	return tty.WindowSize{Width: 100, Height: 30}, nil
}
func (f *feed) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.term.Write(p)
	return len(p), nil
}

// resolve is the color a cell is drawn in.
func resolve(attr *vt.AttributeData, palette map[int]uint32, bg bool) uint32 {
	mode, val := attr.GetFgColorMode(), attr.GetFgColor()
	if bg {
		mode, val = attr.GetBgColorMode(), attr.GetBgColor()
	}
	switch mode {
	case vt.AttrCMRGB:
		return uint32(val) //nolint:gosec // 24 bits
	case vt.AttrCMP16, vt.AttrCMP256:
		if c, ok := palette[val]; ok {
			return c
		}
		if val == 0 {
			return xtermGoBlack
		}
		return 0xffffff // other entries are not what is being checked
	}
	return 0 // the default background, which is black
}

// The cells the game draws on a black background must be black in the terminal.
func TestBlackIsBlack(t *testing.T) {
	opts := vt.NewOptions()
	opts.Cols, opts.Rows = 100, 30
	term := vt.NewTerminal(opts)
	palette := map[int]uint32{}
	var pmu sync.Mutex
	term.InputHandler().OnColor = func(events []vt.ColorEvent) {
		pmu.Lock()
		defer pmu.Unlock()
		for _, e := range events {
			switch e.Type {
			case vt.ColorRequestSet:
				palette[e.Index] = uint32(e.Color[0])<<16 | uint32(e.Color[1])<<8 | uint32(e.Color[2]) //nolint:gosec // channels
			case vt.ColorRequestRestore:
				delete(palette, e.Index)
			}
		}
	}
	pr, pw := io.Pipe()
	f := &feed{term: term, in: pr}
	screen, err := tcell.NewTerminfoScreenFromTty(f, tcell.OptTerm("xterm-256color"), tcell.OptColors(1<<24))
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() { done <- run(screen, &lockedWriter{f}) }()

	// Start, then fly up and right so the view scrolls.
	keys := []string{"\r", " "}
	for i := 0; i < 12; i++ {
		keys = append(keys, "\x1b[A", "\x1b[C")
	}
	var wrong, black int
	check := func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		pmu.Lock()
		defer pmu.Unlock()
		buf := term.Buffer()
		cell := vt.NewCellData()
		for y := 0; y < opts.Rows; y++ {
			line := buf.Lines.Get(buf.YBase + y)
			for x := 0; x < opts.Cols; x++ {
				line.LoadCell(x, cell)
				if cell.IsBgPalette() && cell.GetBgColor() == 0 {
					black++
					if got := resolve(&cell.AttributeData, palette, true); got != 0 {
						wrong++
					}
				}
			}
		}
	}
	for _, k := range keys {
		time.Sleep(250 * time.Millisecond)
		pw.Write([]byte(k)) //nolint:errcheck,gosec // the reader may be gone
		check()
	}
	time.Sleep(300 * time.Millisecond)
	check()
	pw.Write([]byte("\x1b")) //nolint:errcheck,gosec // the reader may be gone
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("game did not exit")
	}
	if black == 0 {
		t.Fatal("nothing was painted with palette color 0")
	}
	if wrong > 0 {
		t.Errorf("%d of %d cells painted with palette color 0 are not black in the terminal", wrong, black)
	}
}

type lockedWriter struct{ f *feed }

func (l *lockedWriter) Write(p []byte) (int, error) { return l.f.Write(p) }
