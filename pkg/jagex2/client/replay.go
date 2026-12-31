package client

import (
	"net"

	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// Replay is what a client needs to show a recorded session: what a server sent
// to somebody's client, sent again. Such a client skips the title screen, reads
// from Dial's connection instead of a server's, and takes the opcodes for not
// enciphered. Java: no equivalent.
//
// The recording has to begin as a server does: eight bytes in the place of its
// seed, whatever they are, and the byte 2 for a login that succeeded (18 for one
// of a moderator). What the client sends means nothing; the connection's Write
// should throw it away.
type Replay struct {
	// Dial opens the connection to read the recording from.
	Dial func() (net.Conn, error)
	// Ready, if set, is called when the client has logged in and handles what it
	// reads from here on. Loading takes seconds, and a recording that is played
	// at the speed at which it was made should not begin before it is done.
	Ready func()
}

// seedCiphers sets the ciphers of the opcodes, those the client sends and
// those it reads.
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
