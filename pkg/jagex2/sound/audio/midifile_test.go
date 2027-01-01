package audio

import (
	"testing"

	"github.com/sinshu/go-meltysynth/meltysynth"
)

// note is a track of one note.
const note = "MThd\x00\x00\x00\x06\x00\x00\x00\x01\x00\x60" +
	"MTrk\x00\x00\x00\x0c\x00\x90\x40\x40\x60\x80\x40\x40\x00\xff\x2f\x00"

func TestReadMidi(t *testing.T) {
	if file, err := readMidi([]byte(note)); err != nil || file.GetLength() <= 0 {
		t.Errorf("a track of one note is not read: %v", err)
	}
	for name, data := range map[string]string{
		"fewer than no tracks": "MThd\x00\x00\x00\x06\x00\x00\x80\x00\x00\x60",
		"no track":             "MThd\x00\x00\x00\x06\x00\x00\x00\x00\x00\x60",
		"a track of months": "MThd\x00\x00\x00\x06\x00\x00\x00\x01\x00\x01" +
			"MTrk\x00\x00\x00\x08\xff\xff\xff\x7f\xff\x2f\x00",
	} {
		if _, err := readMidi([]byte(data)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func FuzzReadMidi(f *testing.F) {
	f.Add([]byte(note))
	f.Fuzz(func(t *testing.T, data []byte) {
		file, err := readMidi(data)
		if err == nil && (file.GetLength() < 0 || file.GetLength() > maxTrack) {
			t.Errorf("a track of %v", file.GetLength())
		}
	})
}

// TestRenderBroken: a track that the library cannot play is silent from there on.
func TestRenderBroken(t *testing.T) {
	var broken meltysynth.MidiFileSequencer
	left, right := []float32{1, 1}, []float32{1, 1}
	if renderTrack(&broken, left, right) {
		t.Error("a sequencer without a track has played")
	}
	if left[0] != 0 || right[1] != 0 {
		t.Error("not silent")
	}
}
