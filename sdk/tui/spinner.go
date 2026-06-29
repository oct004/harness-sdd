package tui

import (
	"fmt"
	"time"
)

// Spinner is a simple terminal spinner that renders a cycling frame
// at a fixed interval. Call Start to begin the animation loop, then
// Stop to receive the final frame and terminate the goroutine.
//
// Usage:
//
//	sp := tui.NewSpinner("thinking...")
//	sp.Start()
//	// ... work ...
//	sp.Stop()
type Spinner struct {
	frames  []string
	message string
	stop    chan struct{}
	done    chan struct{}
}

// Default spinner frames (braille cycle). Fast visual feedback
// without drawing attention.
var defaultSpinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// NewSpinner returns a spinner with the default braille frames.
func NewSpinner(message string) *Spinner {
	return &Spinner{
		frames:  defaultSpinnerFrames,
		message: message,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
	}
}

// Start begins the animation loop. The spinner writes a line to
// stdout every 80ms. It does NOT print newlines; the caller is
// responsible for managing line positioning.
//
// Start returns immediately; the spinner runs in its own goroutine.
func (s *Spinner) Start() {
	go func() {
		ticker := time.NewTicker(80 * time.Millisecond)
		defer ticker.Stop()
		fi := 0
		for {
			select {
			case <-s.stop:
				close(s.done)
				return
			case <-ticker.C:
				frame := s.frames[fi%len(s.frames)]
				// Write the frame and move cursor back so the next frame
				// overwrites it. \r returns to column 0.
				fmt.Printf("\r%s %s", style(frame, ColorCyan), style(s.message, ColorDim))
				fi++
			}
		}
	}()
}

// Stop terminates the spinner goroutine and returns. Blocks until
// the goroutine has exited.
func (s *Spinner) Stop() {
	close(s.stop)
	<-s.done
	// Clear the spinner line.
	fmt.Print("\r\033[K")
}
