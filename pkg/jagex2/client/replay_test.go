package client

import (
	"errors"
	"net"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestReplay_OpenSocket: a client with a Replay reads from the recording and
// never from a server.
func TestReplay_OpenSocket(t *testing.T) {
	recording, end := net.Pipe()
	t.Cleanup(func() { _ = recording.Close(); _ = end.Close() })
	c := &Client{Replay: &Replay{Dial: func() (net.Conn, error) { return recording, nil }}}
	got, err := c.OpenSocket(clientextras.WorldPort)
	if err != nil || got != recording {
		t.Errorf("OpenSocket() = %v, %v, want the recording", got, err)
	}

	broken := errors.New("no recording")
	c.Replay.Dial = func() (net.Conn, error) { return nil, broken }
	if _, err := c.OpenSocket(clientextras.WorldPort); !errors.Is(err, broken) {
		t.Errorf("OpenSocket() says %v, want %v", err, broken)
	}
}

// TestReplay_Ciphers: the opcodes of a recording are as they were before they
// were enciphered, so nothing may be subtracted from them; those of a server
// are enciphered as ever.
func TestReplay_Ciphers(t *testing.T) {
	seed := [4]int{1, 2, 3, 4}

	c := &Client{Out: io.Alloc(1), Replay: &Replay{}}
	c.seedCiphers(seed)
	for i := range 300 {
		if in, out := c.RandomIn.TakeNextValue(), c.Out.Random.TakeNextValue(); in != 0 || out != 0 {
			t.Fatalf("value %d of a replay is %d in, %d out, want 0", i, in, out)
		}
	}

	c = &Client{Out: io.Alloc(1)}
	c.seedCiphers(seed)
	wantOut, wantIn := io.NewIsaac(seed), io.NewIsaac([4]int{51, 52, 53, 54})
	for i := range 300 {
		if in, out := c.RandomIn.TakeNextValue(), c.Out.Random.TakeNextValue(); in != wantIn.TakeNextValue() || out != wantOut.TakeNextValue() {
			t.Fatalf("value %d of a game is not the one of its seed", i)
		}
	}
}
