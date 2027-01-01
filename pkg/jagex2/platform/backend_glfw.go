//go:build !js

package platform

import (
	"fmt"
	"strings"

	"github.com/go-gl/gl/v2.1/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

type glTexture struct {
	id   uint32
	w, h int
}

type glfwBackend struct {
	win  *glfw.Window
	w, h int // the game's size, which is the window's in its own unit
	prog uint32
	vbo  uint32 // static unit-quad geometry, uploaded once

	// Attribute/uniform locations, queried once after link. gl.Str + the
	// driver round-trip make per-Blit lookups pure overhead; the per-frame
	// Blit/BeginFrame paths use these cached handles instead.
	aUnit   int32
	uTex    int32
	uScreen int32
	uOrigin int32 // blit top-left in px
	uSize   int32 // blit size in px

	events []Event

	// What the keys without a name of their own give is only known from the
	// character that follows a press: the scancode of the last press, where in
	// events it is if it may still turn out to be a character, and the
	// character of each key by scancode, for its release.
	pressed int
	maybe   int
	chars   map[int]rune
}

// Static unit-quad geometry (two triangles, CCW). aUnit ∈ {0,1}² is both the
// quad corner and the texture UV; the vertex shader scales/offsets it by the
// uSize/uOrigin uniforms, so Blit uploads no geometry per call. Mirrors the
// WebGL backend.
const vertexShaderSrc = `
attribute vec2 aUnit;    // unit-quad corner (0..1), doubles as UV
uniform vec2 uScreen;    // the game's size in its pixels
uniform vec2 uOrigin;    // blit top-left in pixels
uniform vec2 uSize;      // blit size in pixels
varying vec2 vUV;
void main() {
	vec2 px = uOrigin + aUnit * uSize;
	// pixel space -> clip space (flip Y so (0,0) is top-left)
	vec2 ndc = vec2(px.x / uScreen.x * 2.0 - 1.0,
	                1.0 - px.y / uScreen.y * 2.0);
	gl_Position = vec4(ndc, 0.0, 1.0);
	vUV = aUnit;
}` + "\x00"

const fragmentShaderSrc = `
#ifdef GL_ES
precision mediump float;
#endif
varying vec2 vUV;
uniform sampler2D uTex;
void main() { gl_FragColor = texture2D(uTex, vUV); }
` + "\x00"

// newGLFWBackend creates the window and GL context. MUST be called on the
// LockOSThread'd main goroutine (see run_native.go).
func newGLFWBackend(width, height int, title string) *glfwBackend {
	if err := glfw.Init(); err != nil {
		panic(fmt.Sprintf("glfw init: %v", err))
	}
	glfw.WindowHint(glfw.ContextVersionMajor, 2)
	glfw.WindowHint(glfw.ContextVersionMinor, 1)
	glfw.WindowHint(glfw.Resizable, glfw.False)
	win, err := glfw.CreateWindow(width, height, title, nil, nil)
	if err != nil {
		panic(fmt.Sprintf("glfw window: %v", err))
	}
	win.MakeContextCurrent()
	glfw.SwapInterval(0) // vsync OFF — the RunShell sleep pacing governs fps
	if err := gl.Init(); err != nil {
		panic(fmt.Sprintf("gl init: %v", err))
	}
	b := &glfwBackend{win: win, w: width, h: height}
	b.prog = buildProgram()

	// Cache attribute/uniform locations once (see struct comment).
	b.aUnit = gl.GetAttribLocation(b.prog, gl.Str("aUnit\x00"))
	b.uTex = gl.GetUniformLocation(b.prog, gl.Str("uTex\x00"))
	b.uScreen = gl.GetUniformLocation(b.prog, gl.Str("uScreen\x00"))
	b.uOrigin = gl.GetUniformLocation(b.prog, gl.Str("uOrigin\x00"))
	b.uSize = gl.GetUniformLocation(b.prog, gl.Str("uSize\x00"))

	// Upload the static unit quad ONCE. Blit then only sets uOrigin/uSize and
	// draws — no per-blit BufferData or []float32 allocation.
	gl.GenBuffers(1, &b.vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, b.vbo)
	unit := []float32{0, 0, 1, 0, 0, 1, 1, 0, 1, 1, 0, 1}
	gl.BufferData(gl.ARRAY_BUFFER, len(unit)*4, gl.Ptr(unit), gl.STATIC_DRAW)

	b.installCallbacks()
	gl.Disable(gl.DEPTH_TEST)
	gl.Disable(gl.BLEND)
	gl.ClearColor(0, 0, 0, 1)
	return b
}

func buildProgram() uint32 {
	vs := compileShader(vertexShaderSrc, gl.VERTEX_SHADER)
	fs := compileShader(fragmentShaderSrc, gl.FRAGMENT_SHADER)
	p := gl.CreateProgram()
	gl.AttachShader(p, vs)
	gl.AttachShader(p, fs)
	gl.LinkProgram(p)
	var ok int32
	gl.GetProgramiv(p, gl.LINK_STATUS, &ok)
	if ok == gl.FALSE {
		var n int32
		gl.GetProgramiv(p, gl.INFO_LOG_LENGTH, &n)
		log := strings.Repeat("\x00", int(n+1))
		gl.GetProgramInfoLog(p, n, nil, gl.Str(log))
		panic("link: " + log)
	}
	gl.DeleteShader(vs)
	gl.DeleteShader(fs)
	return p
}

func compileShader(src string, kind uint32) uint32 {
	s := gl.CreateShader(kind)
	csrc, free := gl.Strs(src)
	gl.ShaderSource(s, 1, csrc, nil)
	free()
	gl.CompileShader(s)
	var ok int32
	gl.GetShaderiv(s, gl.COMPILE_STATUS, &ok)
	if ok == gl.FALSE {
		var n int32
		gl.GetShaderiv(s, gl.INFO_LOG_LENGTH, &n)
		log := strings.Repeat("\x00", int(n+1))
		gl.GetShaderInfoLog(s, n, nil, gl.Str(log))
		panic("shader compile: " + log)
	}
	return s
}

func (b *glfwBackend) NewTexture(w, h int) Texture {
	var id uint32
	gl.GenTextures(1, &id)
	gl.BindTexture(gl.TEXTURE_2D, id)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, int32(w), int32(h), 0, gl.RGBA, gl.UNSIGNED_BYTE, nil)
	return &glTexture{id: id, w: w, h: h}
}

func (b *glfwBackend) UploadTexture(t Texture, rgba []byte) {
	tex := t.(*glTexture)
	gl.BindTexture(gl.TEXTURE_2D, tex.id)
	gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, 0, int32(tex.w), int32(tex.h),
		gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(rgba))
}

func (b *glfwBackend) BeginFrame() {
	// Everything is drawn in the game's pixels, and the viewport makes them as
	// large as there is room for (see view).
	w, h := b.win.GetFramebufferSize()
	v := fit(b.w, b.h, w, h)
	gl.Viewport(int32(v.x), int32(h-v.y-v.h), int32(v.w), int32(v.h)) // GL counts from the bottom
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.UseProgram(b.prog)
	gl.Uniform2f(b.uScreen, float32(b.w), float32(b.h))
	// (Re)bind the static unit quad + attribute for the frame. Cheap, and keeps
	// the vertex state valid regardless of intervening GL calls (UploadTexture
	// only touches texture state). Mirrors the WebGL backend.
	gl.BindBuffer(gl.ARRAY_BUFFER, b.vbo)
	gl.EnableVertexAttribArray(uint32(b.aUnit))
	gl.VertexAttribPointerWithOffset(uint32(b.aUnit), 2, gl.FLOAT, false, 0, 0)
}

func (b *glfwBackend) Blit(t Texture, x, y int) {
	tex := t.(*glTexture)
	gl.Uniform2f(b.uOrigin, float32(x), float32(y))
	gl.Uniform2f(b.uSize, float32(tex.w), float32(tex.h))
	gl.ActiveTexture(gl.TEXTURE0)
	gl.BindTexture(gl.TEXTURE_2D, tex.id)
	gl.Uniform1i(b.uTex, 0)
	gl.DrawArrays(gl.TRIANGLES, 0, 6)
}

func (b *glfwBackend) EndFrame() {
	b.win.SwapBuffers()
}

// (Threading note: this backend must be constructed and driven on the
// LockOSThread'd main goroutine — see run_native.go. No runtime import here.)

func (b *glfwBackend) PollEvents() []Event {
	b.events, b.maybe = b.events[:0], -1
	glfw.PollEvents() // fires the callbacks below, appending to b.events
	out := make([]Event, len(b.events))
	copy(out, b.events)
	return out
}

func (b *glfwBackend) ShouldClose() bool { return b.win.ShouldClose() }
func (b *glfwBackend) Size() (int, int)  { return b.w, b.h }

func (b *glfwBackend) Destroy() {
	b.win.Destroy()
	glfw.Terminate()
}

// toGame is the game's pixel at a place of the window, which GLFW gives in the
// window's own unit and not in the pixels it is drawn with.
func (b *glfwBackend) toGame(x, y float64) (int, int) {
	w, h := b.win.GetSize()
	return fit(b.w, b.h, w, h).toGame(x, y)
}

func (b *glfwBackend) installCallbacks() {
	b.win.SetCursorPosCallback(func(_ *glfw.Window, x, y float64) {
		gx, gy := b.toGame(x, y)
		b.events = append(b.events, MouseMove{X: gx, Y: gy})
	})
	b.win.SetMouseButtonCallback(func(_ *glfw.Window, btn glfw.MouseButton, action glfw.Action, _ glfw.ModifierKey) {
		x, y := b.toGame(b.win.GetCursorPos())
		button := 1
		if btn == glfw.MouseButtonRight {
			button = 2
		}
		b.events = append(b.events, MouseButton{X: x, Y: y, Button: button, Pressed: action == glfw.Press})
	})
	b.win.SetCursorEnterCallback(func(_ *glfw.Window, entered bool) {
		b.events = append(b.events, MouseCross{Entered: entered})
	})
	b.win.SetFocusCallback(func(_ *glfw.Window, focused bool) {
		b.events = append(b.events, FocusChange{Gained: focused})
	})
	b.win.SetCharCallback(func(_ *glfw.Window, r rune) { b.char(r) })
	b.win.SetKeyCallback(func(_ *glfw.Window, key glfw.Key, scancode int, action glfw.Action, mods glfw.ModifierKey) {
		b.key(key, scancode, action, mods)
	})
}

// key takes what GLFW says of a key. A press that gives a character is followed
// by a call of char.
func (b *glfwBackend) key(key glfw.Key, scancode int, action glfw.Action, mods glfw.ModifierKey) {
	down, emit := keyDownFromAction(action)
	if !emit {
		return
	}
	k, r := glfwKeyToNeutral(key)
	if k == KeyOther {
		if down {
			b.maybe = len(b.events)
		} else {
			r = b.chars[scancode]
		}
	}
	if down {
		b.pressed = scancode
		delete(b.chars, scancode)
	}
	b.events = append(b.events, KeyPress{Key: k, Rune: r, Mods: glfwMods(mods), Down: down})
}

// char takes a character that was typed, the one of the last press.
func (b *glfwBackend) char(r rune) {
	if b.chars == nil {
		b.chars = make(map[int]rune)
	}
	b.chars[b.pressed] = r
	if b.maybe >= 0 && b.maybe == len(b.events)-1 {
		b.events = b.events[:b.maybe]
	}
	b.maybe = -1
	b.events = append(b.events, CharInput{Rune: r})
}

// keyDownFromAction maps a GLFW key action to the neutral KeyPress Down flag and
// whether the event should be emitted at all.
//
// glfw.Repeat (the OS auto-repeat while a key is held) counts as Down, mirroring
// AWT keyPressed and the TS client onkeydown — both fire on every auto-repeat
// and neither filters it. Non-printable sentinel keys (Backspace, Tab, Enter,
// the F-keys, Home/End/PgUp/PgDn) reach the keyQueue only through this callback
// (they emit no CharCallback rune), so dropping Repeat made e.g. a held
// Backspace clear just one character. Printable keys are unaffected: they queue
// via the separate CharCallback (which auto-repeats), and their Repeat KeyPress
// only re-asserts keyHeld in handleKey — it is never pushed to the keyQueue.
func keyDownFromAction(action glfw.Action) (down, emit bool) {
	switch action {
	case glfw.Press, glfw.Repeat:
		return true, true
	case glfw.Release:
		return false, true
	}
	return false, false
}

func glfwMods(m glfw.ModifierKey) Mod {
	var out Mod
	if m&glfw.ModShift != 0 {
		out |= ModShift
	}
	if m&glfw.ModControl != 0 {
		out |= ModCtrl
	}
	if m&glfw.ModAlt != 0 {
		out |= ModAlt
	}
	if m&glfw.ModSuper != 0 {
		out |= ModSuper
	}
	return out
}

// glfwKeyToNeutral maps a GLFW key to a neutral Key. Letters/digits map to
// KeyRune with the rune set (charFor resolves Shift), and keys that the game has
// no name for to KeyOther.
func glfwKeyToNeutral(key glfw.Key) (Key, rune) {
	switch {
	case key >= glfw.KeyA && key <= glfw.KeyZ:
		return KeyRune, rune('A' + (key - glfw.KeyA))
	case key >= glfw.Key0 && key <= glfw.Key9:
		return KeyRune, rune('0' + (key - glfw.Key0))
	}
	switch key {
	case glfw.KeyLeft:
		return KeyLeft, 0
	case glfw.KeyRight:
		return KeyRight, 0
	case glfw.KeyUp:
		return KeyUp, 0
	case glfw.KeyDown:
		return KeyDown, 0
	case glfw.KeyEnter, glfw.KeyKPEnter:
		return KeyReturn, 0
	case glfw.KeyEscape:
		return KeyEscape, 0
	case glfw.KeyHome:
		return KeyHome, 0
	case glfw.KeyEnd:
		return KeyEnd, 0
	case glfw.KeyBackspace:
		return KeyBackspace, 0
	case glfw.KeyDelete:
		return KeyDelete, 0
	case glfw.KeyPageUp:
		return KeyPageUp, 0
	case glfw.KeyPageDown:
		return KeyPageDown, 0
	case glfw.KeyTab:
		return KeyTab, 0
	case glfw.KeyLeftControl, glfw.KeyRightControl:
		return KeyCtrl, 0
	case glfw.KeyLeftShift, glfw.KeyRightShift:
		return KeyShift, 0
	case glfw.KeyLeftAlt, glfw.KeyRightAlt:
		return KeyAlt, 0
	case glfw.KeyF1:
		return KeyF1, 0
	case glfw.KeyF2:
		return KeyF2, 0
	case glfw.KeyF3:
		return KeyF3, 0
	case glfw.KeyF4:
		return KeyF4, 0
	case glfw.KeyF5:
		return KeyF5, 0
	case glfw.KeyF6:
		return KeyF6, 0
	case glfw.KeyF7:
		return KeyF7, 0
	case glfw.KeyF8:
		return KeyF8, 0
	case glfw.KeyF9:
		return KeyF9, 0
	case glfw.KeyF10:
		return KeyF10, 0
	case glfw.KeyF11:
		return KeyF11, 0
	case glfw.KeyF12:
		return KeyF12, 0
	}
	return KeyOther, 0
}
