package audio

import (
	"bytes"
	"fmt"
	"log"
	"time"

	"github.com/sinshu/go-meltysynth/meltysynth"
)

// maxTrack is longer than any track of the game. What says that it is longer is
// broken, and would be rendered for hours.
const maxTrack = 30 * time.Minute

// readMidi reads a track as it came from the server. The library's reader fails
// on some broken ones with a panic, which would end the program, since no game
// loop is around it.
func readMidi(data []byte) (file *meltysynth.MidiFile, err error) {
	defer func() {
		if r := recover(); r != nil {
			file, err = nil, fmt.Errorf("broken: %v", r)
		}
	}()
	file, err = meltysynth.NewMidiFile(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if length := file.GetLength(); length < 0 || length > maxTrack {
		return nil, fmt.Errorf("broken: it would play for %v", length)
	}
	return file, nil
}

// renderTrack renders the next part of a track, and silence when the library
// fails on it.
func renderTrack(seq *meltysynth.MidiFileSequencer, left, right []float32) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("audio/midi: the track is broken: %v", r)
			clear(left)
			clear(right)
			ok = false
		}
	}()
	seq.Render(left, right)
	return true
}
