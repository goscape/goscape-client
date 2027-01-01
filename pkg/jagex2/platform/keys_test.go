package platform

import "testing"

func TestIsCommand(t *testing.T) {
	tests := []struct {
		r    rune
		mods Mod
		want bool
	}{
		{'c', 0, false},
		{'C', ModShift, false},
		{'c', ModCtrl, true},
		{'C', ModCtrl | ModShift, true},
		{']', ModCtrl, true},
		{'1', ModCtrl, false}, // Java has no control character for it, and types it
		{'@', ModCtrl | ModAlt, false},
		{'q', ModCtrl | ModAlt, false}, // AltGr
		{'c', ModSuper, true},
		{'1', ModSuper, true},
	}
	for _, tt := range tests {
		if got := isCommand(tt.r, tt.mods); got != tt.want {
			t.Errorf("isCommand(%q, %v) = %t, want %t", tt.r, tt.mods, got, tt.want)
		}
	}
}
