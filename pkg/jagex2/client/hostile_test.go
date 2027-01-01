package client

import (
	"testing"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/component"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// slow is far more than any loop may take, and than a busy machine makes of it.
const slow = 5 * time.Second

// FuzzServer plays what a server could send, as packets that come one after the
// other. Whatever it is, the client goes on: at worst the session ends, and
// another one can begin.
//
// The client has no game data here but a few interfaces of each type, so a
// packet about an item or an NPC ends the session.
func FuzzServer(f *testing.F) {
	for op, size := range io.SERVERPROT_SIZES[:256] {
		packet := []byte{byte(op)}
		switch size {
		case 0:
			if op != 142 {
				continue
			}
		case -1:
			packet = append(packet, 20)
			size = 20
		case -2:
			packet = append(packet, 0, 20)
			size = 20
		}
		for _, fill := range []byte{0, 1, 0xFF} {
			p := append([]byte{}, packet...)
			for range size {
				p = append(p, fill)
			}
			f.Add(append(p, energy(50)...))
		}
	}
	f.Fuzz(func(t *testing.T, sent []byte) {
		instances := component.Instances
		t.Cleanup(func() { component.Instances = instances })
		component.Instances = make([]*component.Component, 64)
		for i := range 32 {
			component.Instances[i] = &component.Component{
				Id: i, Layer: i &^ 7, Type: i & 7, Width: 50, Height: 20, Scroll: 100, OverLayer: -1,
				InvSlotObjId: make([]int, 4), InvSlotObjCount: make([]int, 4),
			}
		}
		component.Instances[0].ChildID = []int{1, 2, 3, 4, 5, 6, 7}
		component.Instances[0].ChildX, component.Instances[0].ChildY = make([]int, 7), make([]int, 7)

		c := replayClient(t, nil)
		_, _ = c.Replay.Write(sent)
		for range 20 + len(sent)/4 {
			begin := time.Now()
			c.shellLoop()
			if took := time.Since(begin); took > slow {
				t.Errorf("one loop took %v", took)
			}
			if !c.InGame {
				break
			}
		}
		if c.InGame {
			c.Logout()
		}
		if c.LoginFunc("", "", true); !c.InGame {
			t.Errorf("no session after it: %q %q", c.LoginMessage0, c.LoginMessage1)
		}
	})
}
