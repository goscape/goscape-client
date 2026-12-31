package signlink

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// TestCacheFallback: what the cache lacks is fetched from CacheFallback once
// and kept; what is not there either is still missing.
func TestCacheFallback(t *testing.T) {
	want := []byte("the ground of 50,50")
	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.URL.Path != "/maps/m50_50" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(want)
	}))
	t.Cleanup(srv.Close)

	old, oldFallback := store, CacheFallback
	t.Cleanup(func() { store, CacheFallback = old, oldFallback })
	store = newMemStore()

	if got := loadCached("m50_50"); got != nil {
		t.Errorf("without a fallback: %q, want nothing", got)
	}
	CacheFallback = srv.URL + "/maps"
	for range 2 {
		if got := loadCached("m50_50"); !bytes.Equal(got, want) {
			t.Errorf("with a fallback: %q, want %q", got, want)
		}
	}
	if n := asked.Load(); n != 1 {
		t.Errorf("fetched %d times, want once", n)
	}
	if got := loadCached("m1_1"); got != nil {
		t.Errorf("a file that is nowhere: %q, want nothing", got)
	}
	srv.Close()
	if got := loadCached("m2_2"); got != nil {
		t.Errorf("with nobody to ask: %q, want nothing", got)
	}
}
