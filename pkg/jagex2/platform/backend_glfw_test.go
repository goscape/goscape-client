//go:build !js

package platform

import (
	"slices"
	"testing"

	"github.com/go-gl/glfw/v3.3/glfw"
)

// TestKeyDownFromActionRepeatsCountAsDown guards backspace auto-repeat: holding
// a non-printable sentinel key (Backspace, Tab, Enter, the F-keys,
// Home/End/PgUp/PgDn) must keep firing KeyPress{Down:true} on every OS
// auto-repeat. The GLFW key callback is the ONLY source of these sentinels —
// they produce no CharCallback rune — so a dropped glfw.Repeat means e.g.
// holding Backspace clears just one character instead of continuing to clear.
//
// This matches the reference clients: AWT keyPressed fires on OS auto-repeat,
// and the TS client's onkeydown (GameShell.ts) does not filter auto-repeat
// either; both push the sentinel to the keyQueue on every repeat.
func TestKeyDownFromActionRepeatsCountAsDown(t *testing.T) {
	cases := []struct {
		name     string
		action   glfw.Action
		wantDown bool
		wantEmit bool
	}{
		{"press", glfw.Press, true, true},
		{"repeat", glfw.Repeat, true, true},
		{"release", glfw.Release, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			down, emit := keyDownFromAction(tc.action)
			if emit != tc.wantEmit {
				t.Fatalf("emit = %v, want %v", emit, tc.wantEmit)
			}
			if down != tc.wantDown {
				t.Fatalf("down = %v, want %v", down, tc.wantDown)
			}
		})
	}
}

// TestKeysWithoutAName: a key that the game has no name for goes down as its
// character, if it gives one, and comes up with it; one that gives none does
// both as a key, as Java reports it with the character 65535.
func TestKeysWithoutAName(t *testing.T) {
	b := &glfwBackend{maybe: -1}
	b.key(glfw.KeySlash, 61, glfw.Press, 0)
	b.char('/')
	b.key(glfw.KeyCapsLock, 66, glfw.Press, 0)
	b.key(glfw.KeyComma, 59, glfw.Press, glfw.ModShift)
	b.char('<')
	b.key(glfw.KeySlash, 61, glfw.Release, 0)
	b.key(glfw.KeyComma, 59, glfw.Release, 0)
	b.key(glfw.KeyCapsLock, 66, glfw.Release, 0)
	b.key(glfw.KeyA, 38, glfw.Press, 0)
	b.char('a')
	b.key(glfw.KeyA, 38, glfw.Release, 0)
	want := []Event{
		CharInput{'/'},
		KeyPress{Key: KeyOther, Down: true},
		CharInput{'<'},
		KeyPress{Key: KeyOther, Rune: '/'},
		KeyPress{Key: KeyOther, Rune: '<'},
		KeyPress{Key: KeyOther},
		KeyPress{Key: KeyRune, Rune: 'A', Down: true}, CharInput{'a'},
		KeyPress{Key: KeyRune, Rune: 'A'},
	}
	if !slices.Equal(b.events, want) {
		t.Errorf("events are\n%#v, want\n%#v", b.events, want)
	}
}
