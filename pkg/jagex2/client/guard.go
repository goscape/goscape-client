package client

import (
	"log"
	"runtime/debug"

	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/world3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix3d"
)

// guarded runs one loop or one picture of the client, and ends the session when
// it fails.
//
// What a server sends can be wrong without Read, whose own catch ends the
// session, noticing it: the number of an interface that does not exist is only
// looked up when the interface is drawn.
//
// DEVIATION: the exception ends Java's client thread, and the applet stands
// still. Here it would end the program, and with it whatever has the client in
// it. The player finds themself at the title instead, as after a fault in
// Read. Outside a session there is nothing to go back to, and the program ends.
func (c *Client) guarded(part func()) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if !c.InGame {
			panic(r)
		}
		log.Printf("client: the session is ended by a fault: %v\n%s", r, debug.Stack())
		c.Logout()
		// What a picture that was not finished leaves behind would end the next
		// session too: the lines of an interface, by which the scene would be
		// drawn, and the squares of a scene that is gone.
		pix3d.LineOffset = c.AreaViewportOffsets
		world3d.DrawTileQueue.Clear()
	}()
	part()
}
