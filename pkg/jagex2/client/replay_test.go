package client

import (
	"errors"
	"net"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/world"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixmap"
	"github.com/zsrv/goscape-client/pkg/jagex2/io"
	"github.com/zsrv/goscape-client/pkg/jagex2/platform/platformtest"
)

// replayClient is a client that shows a recording and has nobody to connect to.
func replayClient(t *testing.T, next func(c *Client) Step) *Client {
	t.Helper()
	t.Cleanup(platformtest.Install())
	transport, dial := clientextras.Transport, clientextras.DialInProc
	t.Cleanup(func() { clientextras.Transport, clientextras.DialInProc = transport, dial })
	clientextras.Transport = clientextras.TransportInProc
	clientextras.DialInProc = func(int) (net.Conn, error) {
		t.Error("a client that shows a recording connects to a server")
		return nil, errors.New("no server")
	}

	c := NewClient()
	c.Scene = world.NewWorld(c.LevelHeightMap, 104, 4, 104)
	for i := range 4 {
		c.LevelCollisionMap[i] = dash3d.NewCollisionMap(104, 104)
	}
	c.AreaChatback = pixmap.NewPixMap(1, 1) // the game's screen is there, without its pictures
	c.MouseTracking = NewMouseTracking(c)
	c.Replay = &Replay{Next: next}
	c.LoginFunc("", "", true)
	if !c.InGame {
		t.Fatalf("not in the game: %q %q", c.LoginMessage0, c.LoginMessage1)
	}
	return c
}

// energy is the packet that says how much energy to run the player has left.
func energy(percent byte) []byte { return []byte{SERVERPROT_UPDATE_RUNENERGY, percent} }

// TestReplay_Steps: packets are handled by the loop after they were written and
// by no other, and a picture ends the loops.
func TestReplay_Steps(t *testing.T) {
	var seen []int
	steps := []Step{StepLoop, StepLoop, StepLoop, StepDraw}
	c := replayClient(t, func(c *Client) Step {
		seen = append(seen, c.Energy)
		i := len(seen) - 1
		if i < 2 {
			_, _ = c.Replay.Write(energy(byte(50 + i)))
		}
		return steps[i]
	})
	loops := clientextras.LoopCycle
	c.replayLoops()
	if want := []int{0, 50, 51, 51}; len(seen) != 4 || [4]int(seen) != [4]int(want) {
		t.Errorf("the energy was %v at each step, want %v", seen, want)
	}
	if n := clientextras.LoopCycle - loops; n != 3 {
		t.Errorf("%d loops, want 3", n)
	}
}

// TestReplay_Restart: the recording begins anew, without what was left of it.
func TestReplay_Restart(t *testing.T) {
	steps := []Step{StepLoop, StepRestart, StepLoop, StepDraw}
	n := 0
	c := replayClient(t, func(c *Client) Step {
		n++
		switch n {
		case 1:
			_, _ = c.Replay.Write(energy(70))
		case 2:
			c.PlayerCount = 5
			_, _ = c.Replay.Write(energy(71))
		case 3:
			if !c.InGame || c.PlayerCount != 0 {
				t.Errorf("after the restart: in the game %t, %d players, want a new login", c.InGame, c.PlayerCount)
			}
		}
		return steps[n-1]
	})
	c.replayLoops()
	if n != 4 || c.Energy != 70 {
		t.Errorf("%d steps and an energy of %d, want 4 and 70", n, c.Energy)
	}
}

// TestReplay_Gap: a recording in which nothing came for long is no lost
// connection.
func TestReplay_Gap(t *testing.T) {
	n := 0
	c := replayClient(t, func(c *Client) Step {
		if n++; n <= 2000 {
			return StepLoop
		}
		return StepDraw
	})
	c.replayLoops()
	if !c.InGame {
		t.Error("40 seconds without a packet end the recording")
	}
}

// TestReplay_Quiet: a quiet client plays no sound effects.
func TestReplay_Quiet(t *testing.T) {
	c := &Client{}
	if c.quiet() {
		t.Error("a client that plays is quiet")
	}
	c.Replay = &Replay{}
	if c.quiet() {
		t.Error("a client that shows a recording is quiet unasked")
	}
	c.Replay.Quiet = true
	if !c.quiet() || !c.SaveWave([]byte{1}, 1) || !c.ReplayWave() {
		t.Error("Quiet has no effect")
	}
}

// TestSeedCiphers: the opcodes of a server are enciphered as ever, those of a
// recording are not.
func TestSeedCiphers(t *testing.T) {
	seed := [4]int{1, 2, 3, 4}

	c := &Client{Out: io.Alloc(1), Replay: &Replay{}}
	c.seedCiphers(seed)
	for i := range 300 {
		if in, out := c.RandomIn.TakeNextValue(), c.Out.Random.TakeNextValue(); in != 0 || out != 0 {
			t.Fatalf("value %d of a recording is %d in, %d out, want 0", i, in, out)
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
