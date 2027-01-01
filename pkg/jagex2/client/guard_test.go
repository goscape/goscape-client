package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/animframe"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/typ"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/world3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/io/ondemand"
)

// TestGuarded: a fault ends the session and not the program, and the next
// session draws its scene where it belongs.
func TestGuarded(t *testing.T) {
	c := replayClient(t, nil)
	lines := pix3d.LineOffset
	t.Cleanup(func() { pix3d.LineOffset = lines })
	c.AreaViewportOffsets = []int{0, 512, 1024}

	done := false
	c.guarded(func() { done = true })
	if !done || !c.InGame {
		t.Fatalf("done %t, in the game %t after a loop without a fault", done, c.InGame)
	}

	c.guarded(func() {
		pix3d.LineOffset = []int{0}
		world3d.DrawTileQueue.AddTail(typ.NewSquare(0, 0, 0).DrawQueueNode)
		_ = pix3d.LineOffset[len(c.AreaViewportOffsets)]
	})
	if c.InGame {
		t.Error("still in the game after a fault")
	}
	if len(pix3d.LineOffset) != 3 {
		t.Error("the scene would be drawn by the lines of an interface")
	}
	if world3d.DrawTileQueue.Head() != nil {
		t.Error("the next scene would begin with squares of this one")
	}

	defer func() {
		if recover() == nil {
			t.Error("a fault of our own outside a session is hidden")
		}
	}()
	c.guarded(func() { panic("ours") })
}

// TestTakeFile: a broken file is left out, also at the title.
func TestTakeFile(t *testing.T) {
	animframe.Init(1)
	(&Client{}).takeFile(&ondemand.OnDemandRequest{Archive: 1, Data: []byte{1}})
}
