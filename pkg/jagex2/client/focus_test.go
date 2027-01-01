package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/platform"
)

// TestFocusGained: Java's focusGained calls refresh(), with which the client
// draws its whole frame anew.
func TestFocusGained(t *testing.T) {
	c := NewClient()
	c.RedrawFrame = false
	c.dispatchInputEvent(platform.FocusChange{Gained: false})
	if c.RedrawFrame {
		t.Error("losing the focus draws the frame anew")
	}
	c.dispatchInputEvent(platform.FocusChange{Gained: true})
	if !c.Refresh || !c.RedrawFrame {
		t.Errorf("after gaining the focus Refresh is %t and RedrawFrame %t, want both", c.Refresh, c.RedrawFrame)
	}
}
