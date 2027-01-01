package client

import (
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d"
	jio "github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestTryMove_OutsideTheScene: a server can put the player where the client has
// no map (a teleport whose map has not come yet, or a broken one). There is no way
// from there, and looking for one does not end the client.
func TestTryMove_OutsideTheScene(t *testing.T) {
	c := NewClient()
	c.Out = jio.NewPacket(make([]byte, 5000))
	c.LevelCollisionMap[0] = dash3d.NewCollisionMap(104, 104)
	for _, at := range [][2]int{{-7, 50}, {50, -1}, {104, 50}, {50, 111}} {
		if c.TryMove(at[0], 0, true, 52, at[1], 3, 0, 52, 0, 0, 0) {
			t.Errorf("there is a way from %v", at)
		}
	}
	if !c.TryMove(50, 0, true, 52, 50, 3, 0, 52, 0, 0, 0) {
		t.Error("there is no way from 50, 50 to 52, 52 on free ground")
	}
}
