package client

import (
	"bytes"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/jagex2/io/clientstream"
)

// Replay makes a client show a recorded session instead of playing: what a
// server sent to somebody's client, sent again. Such a client has no title
// screen and no login, connects to no game server and runs by the clock of the
// recording. Java: no equivalent.
//
// Everything about it happens on the goroutine of the game: Next is called
// there, and the other fields and Write are for Next's use.
type Replay struct {
	// Next is asked what to do next, again and again, from the moment the
	// client has loaded and stands at the beginning of the recording.
	//
	// A game loop is 20 ms of the recording's time. To show it as it was, Next
	// writes the packets of the 20 ms that follow, in the order they came in,
	// says StepLoop, and says StepDraw once the recording's time has caught up
	// with the time it wants to show. So the recording stands still while Next
	// says StepDraw only, and is fast for as long as it says StepLoop; pictures
	// in between are worth their time only if somebody looks at them.
	//
	// c is the client itself, for its state: whether it is in the game, where
	// its camera stands.
	Next func(c *Client) Step

	// Quiet keeps the client from playing sound effects, for a recording that
	// runs faster than one can listen.
	Quiet bool

	packets bytes.Buffer
}

// Step is what a client that shows a recorded session does next.
type Step int

const (
	// StepDraw draws a picture and waits until the next one is due.
	StepDraw Step = iota
	// StepLoop runs one loop of the game, 20 ms of the recording.
	StepLoop
	// StepRestart goes back to the beginning of the recording. Packets that were
	// written and not handled yet are dropped. The client is then as after a
	// logout and a new login, so what an interface was told and nothing takes
	// back (a colour, a text) is still there.
	StepRestart
)

// Write hands the client packets that the server sent: each with its opcode as
// it was before it was enciphered, its length where the opcode has one that
// varies, and its content. The loop that follows handles them, or the first five
// of them, as for a connection. It never fails.
func (r *Replay) Write(packets []byte) (int, error) { return r.packets.Write(packets) }

// replayGreeting is what this revision's LoginFunc reads from a server that
// lets a player in: eight bytes it does nothing with, 0 for "go on", the eight
// of the seed, 2 for a login that succeeded, and after it the player's staff
// level and whether the server wants to know of the mouse.
var replayGreeting = []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0}

// connect opens the stream to the game server, or to the recording that is
// shown instead of one.
func (c *Client) connect() (*clientstream.ClientStream, error) {
	if c.Replay != nil {
		c.Replay.packets.Reset()
		_, _ = c.Replay.Write(replayGreeting)
		return clientstream.NewRecording(&c.Replay.packets), nil
	}
	conn, err := c.OpenSocket(clientextras.WorldPort)
	if err != nil {
		return nil, err
	}
	return clientstream.NewClientStream(conn), nil
}

// seedCiphers sets the ciphers of the opcodes, those the client sends and those
// it reads. In a recording nothing is enciphered.
func (c *Client) seedCiphers(seed [4]int) {
	if c.Replay != nil {
		c.Out.Random, c.RandomIn = io.NewNoopIsaac(), io.NewNoopIsaac()
		return
	}
	c.Out.Random = io.NewIsaac(seed)
	for i := range seed {
		seed[i] += 50
	}
	c.RandomIn = io.NewIsaac(seed)
}

// quiet says whether sound effects are not to be played now.
func (c *Client) quiet() bool { return c.Replay != nil && c.Replay.Quiet }

// replayLoops runs the loops before the next picture, as many as the recording
// wants.
func (c *Client) replayLoops() {
	for {
		switch c.Replay.Next(c) {
		case StepLoop:
			c.shellLoop()
		case StepRestart:
			c.Logout()
			c.LoginFunc("", "", true)
		default:
			return
		}
	}
}
