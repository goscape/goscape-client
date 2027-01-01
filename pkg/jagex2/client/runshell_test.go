package client

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix2d"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform/platformtest"
)

// clickedBackend is clicked when the time has come, and notes when pictures are
// begun.
type clickedBackend struct {
	platform.Backend
	c       *Client
	click   time.Time
	frames  []time.Time
	clicked time.Time // when the client was told of it
}

func (b *clickedBackend) PollEvents() []platform.Event {
	if !b.clicked.IsZero() || time.Now().Before(b.click) {
		return nil
	}
	b.clicked = time.Now()
	return []platform.Event{platform.MouseButton{X: 5, Y: 6, Button: 1, Pressed: true}}
}

func (b *clickedBackend) BeginFrame() {
	b.frames = append(b.frames, time.Now())
	if !b.clicked.IsZero() {
		b.c.State = -2 // that is enough
	}
}

// TestRunShell_InputOfTheSleep: a click made while the client waits for its next
// loop is there when that loop runs, not one later. In Java the thread of the
// window takes it meanwhile.
func TestRunShell_InputOfTheSleep(t *testing.T) {
	t.Cleanup(pix2d.Reset)
	defer platformtest.Install()()
	started, lowMemory := AlreadyStarted, LowMemory
	t.Cleanup(func() { AlreadyStarted, LowMemory = started, lowMemory })
	AlreadyStarted = true // a second client shows an error and loads nothing
	LowMemory = true      // and, with this, has no music

	synctest.Test(t, func(t *testing.T) {
		c := NewClient()
		b := &clickedBackend{Backend: platform.Active, c: c, click: time.Now().Add(205 * time.Millisecond)}
		platform.Active = b
		c.RunShell()
		if last := b.frames[len(b.frames)-1]; !last.Equal(b.clicked) {
			t.Errorf("the client took the click %v before it ran the loop for it", last.Sub(b.clicked))
		}
	})
}
