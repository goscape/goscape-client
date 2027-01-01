//go:build js

package audio

import (
	"syscall/js"
	"testing"
)

// fakeContext is an AudioContext whose clock the test sets, and which notes the
// time that each source is started for.
type fakeContext struct {
	now    float64
	starts []float64
}

func newFakeContext(t *testing.T) *fakeContext {
	f := &fakeContext{}
	oldContext, oldGain := ac, musicGain
	t.Cleanup(func() { ac, musicGain = oldContext, oldGain })
	nothing := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	start := js.FuncOf(func(_ js.Value, args []js.Value) any {
		f.starts = append(f.starts, args[0].Float())
		return nil
	})
	source := js.FuncOf(func(js.Value, []js.Value) any {
		return map[string]any{"connect": nothing, "disconnect": nothing, "stop": nothing, "start": start}
	})
	t.Cleanup(func() { nothing.Release(); start.Release(); source.Release() })
	ac = js.ValueOf(map[string]any{"createBufferSource": source, "currentTime": 0})
	musicGain = js.ValueOf(map[string]any{})
	return f
}

func (f *fakeContext) wait(seconds float64) {
	f.now += seconds
	ac.Set("currentTime", f.now)
}

// TestFeed: chunks are played one after the other, from when the first is there,
// however long that took, and no two at a time when one is late.
func TestFeed(t *testing.T) {
	const frames = SampleRate / 5 // of each chunk
	const length = 0.2            // the same in seconds
	tests := []struct {
		name    string
		waits   []float64 // how long each chunk takes to make
		want    []float64 // when each begins
		wantEnd float64
	}{
		{"at once", []float64{0, 0, 0}, []float64{0.05, 0.25, 0.45}, 0.65},
		{"after the SoundFont came", []float64{3, 0.01, 0.01}, []float64{3.05, 3.25, 3.45}, 3.65},
		{"one is late", []float64{1, 0.01, 2, 0.01}, []float64{1.05, 1.25, 3.06, 3.26}, 3.46},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeContext(t)
			d, s := newWebMidiDriver(), &musicStream{}
			d.cur = s
			chunks := func(yield func(js.Value) bool) {
				for _, w := range tt.waits {
					f.wait(w)
					if !yield(js.ValueOf(map[string]any{"length": frames})) {
						return
					}
				}
			}
			if !d.feed(s, chunks, length*float64(len(tt.waits)), 0) {
				t.Error("feed says that it was superseded")
			}
			if len(f.starts) != len(tt.want) {
				t.Fatalf("%d chunks are scheduled, want %d", len(f.starts), len(tt.want))
			}
			for i, want := range tt.want {
				if diff := f.starts[i] - want; diff > 1e-6 || diff < -1e-6 {
					t.Errorf("chunk %d begins at %v, want %v", i, f.starts[i], want)
				}
			}
			if diff := d.musicalEnd - tt.wantEnd; diff > 1e-6 || diff < -1e-6 {
				t.Errorf("the track ends at %v, want %v", d.musicalEnd, tt.wantEnd)
			}
		})
	}
}

// TestFeed_Superseded: a newer command ends it, and its chunks are no whole
// track to keep.
func TestFeed_Superseded(t *testing.T) {
	f := newFakeContext(t)
	d, s := newWebMidiDriver(), &musicStream{}
	d.cur = s
	chunks := func(yield func(js.Value) bool) {
		for i := 0; ; i++ {
			if i == 2 {
				d.gen.Add(1)
			}
			if !yield(js.ValueOf(map[string]any{"length": 10})) {
				return
			}
		}
	}
	if d.feed(s, chunks, 1, 0) {
		t.Error("feed says that it came to the end")
	}
	if len(f.starts) != 2 {
		t.Errorf("%d chunks are scheduled, want the 2 before the newer command", len(f.starts))
	}
}
