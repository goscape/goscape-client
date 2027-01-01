package client

import (
	"bytes"
	"testing"
	"testing/synctest"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/inputtracking"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform"
)

// TestKeysRecorded: what the server is sent of the keyboard when it asks for a
// player's input is what Java sends: one press (8) and one release (9) for each
// key, with the character that it gives.
func TestKeysRecorded(t *testing.T) {
	t.Cleanup(inputtracking.SetDisabled)
	letter := platform.KeyPress{Key: platform.KeyRune, Rune: 'A'}
	space := platform.KeyPress{Key: platform.KeyOther, Rune: ' '}
	capsLock := platform.KeyPress{Key: platform.KeyOther}
	escape := platform.KeyPress{Key: platform.KeyEscape}
	ctrl := platform.KeyPress{Key: platform.KeyCtrl}
	ctrlC := platform.KeyPress{Key: platform.KeyRune, Rune: 'C', Mods: platform.ModCtrl}
	down := func(k platform.KeyPress) platform.KeyPress { k.Down = true; return k }

	synctest.Test(t, func(t *testing.T) { // no time passes
		tests := []struct {
			name   string
			events []platform.Event
			want   []byte
		}{
			{"a letter", []platform.Event{down(letter), platform.CharInput{Rune: 'a'}, letter}, []byte{8, 0, 'a', 9, 0, 'a'}},
			{"space", []platform.Event{platform.CharInput{Rune: ' '}, space}, []byte{8, 0, ' ', 9, 0, ' '}},
			{"Caps Lock", []platform.Event{down(capsLock), capsLock}, []byte{8, 0, 0x1F, 9, 0, 0x1F}},
			{"Escape", []platform.Event{down(escape), escape}, []byte{8, 0, 0, 9, 0, 0}},
			{"Ctrl and C", []platform.Event{down(ctrl), down(ctrlC), ctrlC, ctrl}, []byte{8, 0, 5, 8, 0, 0, 9, 0, 0, 9, 0, 5}},
		}
		for _, tt := range tests {
			inputtracking.SetEnabled()
			c := NewClient()
			for _, e := range tt.events {
				c.dispatchInputEvent(e)
			}
			out := inputtracking.OutBuffer
			if got := out.Data[:out.Pos]; !bytes.Equal(got, tt.want) {
				t.Errorf("%s: % x is recorded, Java records % x", tt.name, got, tt.want)
			}
		}
	})
}
