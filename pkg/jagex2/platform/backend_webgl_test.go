//go:build js

package platform

import (
	"slices"
	"syscall/js"
	"testing"
)

// page is a canvas of a browser shown at (100, 50) with the given size, its
// window, and the backend that listens to both. Under node there is no browser,
// but its events there are.
type page struct {
	t              *testing.T
	window, canvas js.Value
	b              *webglBackend
}

func newPage(t *testing.T, shownW, shownH int) *page {
	target := js.Global().Get("EventTarget")
	p := &page{t: t, window: target.New(), canvas: target.New()}
	rect := js.FuncOf(func(js.Value, []js.Value) any {
		return map[string]any{"left": 100, "top": 50, "width": shownW, "height": shownH}
	})
	t.Cleanup(rect.Release)
	p.canvas.Set("getBoundingClientRect", rect)
	p.b = &webglBackend{canvas: p.canvas, w: 765, h: 503}
	p.b.installListeners(p.window)
	t.Cleanup(p.b.Destroy)
	return p
}

// send dispatches an event with the given fields and says whether the page kept
// it from the browser.
func (p *page) send(target js.Value, name string, fields map[string]any) (prevented bool) {
	p.t.Helper()
	e := js.Global().Get("Event").New(name, map[string]any{"cancelable": true})
	js.Global().Get("Object").Call("assign", e, fields)
	target.Call("dispatchEvent", e)
	return e.Get("defaultPrevented").Bool()
}

func (p *page) want(events ...Event) {
	p.t.Helper()
	if got := p.b.PollEvents(); !slices.Equal(got, events) {
		p.t.Errorf("events are\n%#v, want\n%#v", got, events)
	}
}

func mouse(x, y float64, button int) map[string]any {
	return map[string]any{"clientX": x, "clientY": y, "button": button}
}

// TestMouse: the game's pixels are counted from the canvas's corner.
func TestMouse(t *testing.T) {
	p := newPage(t, 765, 503)
	p.send(p.canvas, "mousemove", mouse(110, 70, 0))
	p.send(p.canvas, "mousedown", mouse(110, 70, 2))
	p.send(p.window, "mouseup", mouse(111, 71, 2)) // from the canvas, where nobody listens for it
	p.want(MouseMove{10, 20}, MouseButton{10, 20, 2, true}, MouseButton{11, 21, 2, false})
}

// TestMouse_Scaled: a canvas that the page shows twice as large.
func TestMouse_Scaled(t *testing.T) {
	p := newPage(t, 2*765, 2*503)
	p.send(p.canvas, "mousemove", mouse(100+2*764+1, 50+2*502+1, 0))
	p.want(MouseMove{764, 502})
}

// TestMouse_LetGoOutside: a button pressed on the canvas is let go wherever
// that happens, and until then the game is told where the mouse is. What begins
// outside is none of the game's.
func TestMouse_LetGoOutside(t *testing.T) {
	p := newPage(t, 765, 503)
	p.send(p.window, "mousemove", mouse(10, 10, 0))
	p.send(p.window, "mouseup", mouse(10, 10, 0))
	p.want()
	p.send(p.canvas, "mousedown", mouse(110, 70, 0))
	p.send(p.canvas, "mouseleave", nil)
	p.send(p.window, "mousemove", mouse(90, 1000, 0))
	p.send(p.window, "mouseup", mouse(80, 1000, 0))
	p.send(p.window, "mousemove", mouse(70, 1000, 0))
	p.want(MouseButton{10, 20, 1, true}, MouseCross{false}, MouseMove{-10, 950}, MouseButton{-20, 950, 1, false})
}

func key(code, key string, mods ...string) map[string]any {
	fields := map[string]any{"code": code, "key": key, "shiftKey": false, "ctrlKey": false, "altKey": false, "metaKey": false}
	for _, m := range mods {
		fields[m] = true
	}
	return fields
}

// TestKeys: what the game is told of a key, and which keys the browser gets.
func TestKeys(t *testing.T) {
	tests := []struct {
		name      string
		down      map[string]any
		want      []Event
		prevented bool
	}{
		{"a letter", key("KeyA", "a"), []Event{KeyPress{Key: KeyRune, Rune: 'A', Down: true}, CharInput{'a'}}, true},
		{"an arrow", key("ArrowLeft", "ArrowLeft"), []Event{KeyPress{Key: KeyLeft, Down: true}}, true},
		{"space", key("Space", " "), []Event{CharInput{' '}}, true},
		{"a slash", key("Slash", "/"), []Event{CharInput{'/'}}, true},
		{"a quote", key("Quote", "'"), []Event{CharInput{'\''}}, true},
		{"Caps Lock", key("CapsLock", "CapsLock"), []Event{KeyPress{Key: KeyOther, Down: true}}, false},
		{"Ctrl and C", key("KeyC", "c", "ctrlKey"), []Event{KeyPress{Key: KeyRune, Rune: 'C', Mods: ModCtrl, Down: true}}, true},
		{"AltGr and Q", key("KeyQ", "@", "ctrlKey", "altKey"), []Event{KeyPress{Key: KeyRune, Rune: 'Q', Mods: ModCtrl | ModAlt, Down: true}, CharInput{'@'}}, true},
		{"the full screen", key("F11", "F11"), []Event{KeyPress{Key: KeyF11, Down: true}}, false},
		{"the developer tools", key("F12", "F12"), []Event{KeyPress{Key: KeyF12, Down: true}}, false},
		{"F5", key("F5", "F5"), []Event{KeyPress{Key: KeyF5, Down: true}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newPage(t, 765, 503)
			if got := p.send(p.window, "keydown", tt.down); got != tt.prevented {
				t.Errorf("kept from the browser: %t, want %t", got, tt.prevented)
			}
			p.want(tt.want...)
		})
	}

	p := newPage(t, 765, 503)
	p.send(p.window, "keyup", key("Slash", "?", "shiftKey"))
	p.send(p.window, "keyup", key("CapsLock", "CapsLock"))
	p.send(p.window, "keyup", key("KeyA", "a"))
	p.want(KeyPress{Key: KeyOther, Rune: '?', Mods: ModShift}, KeyPress{Key: KeyOther}, KeyPress{Key: KeyRune, Rune: 'A'})
}
