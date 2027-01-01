package ondemand

import (
	"bytes"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/io/clientstream"
)

// FuzzReplies plays what an on-demand server could answer: the headers and the
// parts of files that were asked for, and of others.
func FuzzReplies(f *testing.F) {
	whole := []byte{0, 0, 1, 0, 4, 0, 1, 2, 3, 4}
	f.Add(whole)
	f.Add([]byte{0, 0, 1, 0, 0, 0})                               // refused
	f.Add([]byte{0, 0, 1, 2, 0, 1, 9, 9, 9})                      // the second part before the first
	f.Add([]byte{3, 0, 9, 0, 3, 0, 1, 2, 3})                      // not asked for
	f.Add([]byte{0, 0, 1, 0, 4, 9, 1, 2, 3, 4})                   // a part beyond the end
	f.Add(append([]byte{0, 0, 1, 2, 8, 0}, make([]byte, 520)...)) // two parts, one cut short
	f.Fuzz(func(t *testing.T, replies []byte) {
		od := New(buildMinimalVersionlist(3, 0), &fakeApp{}, nil)
		now := int64(0)
		od.now = func() int64 { now += 1000; return now }
		var sent bytes.Buffer
		od.stream = clientstream.NewRecording(&sent)
		pushPending(od, 0, 1, true)
		pushPending(od, 0, 2, false)
		od.Run()
		for half := range 2 {
			sent.Write(replies[half*len(replies)/2 : (half+1)*len(replies)/2])
			for range 5 {
				od.Run()
			}
			for od.Cycle() != nil {
			}
		}
	})
}
