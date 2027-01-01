//go:build linux && !js

package platform

import (
	"image/color"
	"os"
	"runtime"
	"testing"

	"github.com/go-gl/gl/v2.1/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// TestWindow_Scaled: in a window whose picture is drawn with more pixels than
// the game has, the picture fills it, and what is clicked is what is seen there.
// X11 has no such window, so this one is made larger than the game afterwards;
// what the backend goes by is the same.
func TestWindow_Scaled(t *testing.T) {
	if os.Getenv("TEST_WINDOW") == "" {
		t.Skip("opens a window only when TEST_WINDOW is set, as `make test-window` does")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const w, h = 76, 50

	b := newGLFWBackend(w, h, "test")
	defer b.Destroy()
	for _, size := range [][2]int{{w, h}, {2 * w, 2 * h}, {3*w + 40, 3 * h}} {
		b.win.SetSize(size[0], size[1])
		for range 200 {
			glfw.WaitEventsTimeout(0.01)
			if fw, fh := b.win.GetFramebufferSize(); fw == size[0] && fh == size[1] {
				break
			}
		}
		fw, fh := b.win.GetFramebufferSize()
		if fw != size[0] || fh != size[1] {
			t.Skipf("the window does not take the size %v", size)
		}
		if gw, gh := b.Size(); gw != w || gh != h {
			t.Errorf("Size() = %d, %d, want the game's", gw, gh)
		}

		// A red picture with a blue pixel in its last corner.
		tex := b.NewTexture(w, h)
		rgba := make([]byte, w*h*4)
		for i := range w * h {
			rgba[i*4], rgba[i*4+3] = 255, 255
		}
		rgba[len(rgba)-4], rgba[len(rgba)-2] = 0, 255
		b.UploadTexture(tex, rgba)
		b.BeginFrame()
		b.Blit(tex, 0, 0)
		at := func(x, y int) color.RGBA {
			var c [4]byte
			gl.ReadPixels(int32(x), int32(fh-1-y), 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&c[0]))
			return color.RGBA{c[0], c[1], c[2], 255}
		}
		v := fit(w, h, fw, fh)
		red, blue, black := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}, color.RGBA{0, 0, 0, 255}
		if c := at(v.x, v.y); c != red {
			t.Errorf("%v: the first corner is %v, want red", size, c)
		}
		if c := at(v.x+v.w-1, v.y+v.h-1); c != blue {
			t.Errorf("%v: the last corner is %v, want blue", size, c)
		}
		if v.x > 0 {
			if c := at(v.x-1, 10); c != black {
				t.Errorf("%v: beside the picture is %v, want black", size, c)
			}
		}
		b.EndFrame()
		if gx, gy := b.toGame(float64(v.x+v.w-1), float64(v.y+v.h-1)); gx != w-1 || gy != h-1 {
			t.Errorf("%v: the last corner is the game's %d, %d", size, gx, gy)
		}
	}
}
