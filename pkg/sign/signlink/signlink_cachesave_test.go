package signlink

import (
	"bytes"
	"testing"
	"time"
)

// TestCacheSave_Large: the SoundFont is larger than what Java's signlink saves,
// and has to be kept like everything else.
func TestCacheSave_Large(t *testing.T) {
	store := newMemStore()
	done := make(chan struct{})
	go func() { // what Run does for a request to save
		defer close(done)
		mu.Lock()
		for SaveReq == "" {
			mu.Unlock()
			time.Sleep(time.Millisecond)
			mu.Lock()
		}
		store.save(SaveReq, SaveBuf[:SaveLen])
		SaveReq = ""
		cond.Broadcast()
		mu.Unlock()
	}()
	data := bytes.Repeat([]byte("font"), 800_000)
	CacheSave("soundfont.sf2", data)
	<-done
	if got := store.load("soundfont.sf2"); !bytes.Equal(got, data) {
		t.Errorf("%d bytes are saved, want all %d", len(got), len(data))
	}
}
