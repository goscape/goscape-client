# Showing a recorded session

A client can show what a server once sent to somebody's client instead of
playing: no title screen, no login, no connection to a game server, and the
recording's clock instead of the real one. That is `client.Replay`
(`pkg/jagex2/client/replay.go`), given to the client through `launch.Options`.
It is the same type on every `rev-*` branch, so one viewer's source builds with
each of them: build it once for each revision, with that revision's commit in
`go.mod` (`go build -modfile=rev-291.mod` keeps one such file beside the other).

## What a recording is

The packets that the server sent, in their order, each with the time it came at:

- the opcode as it was **before** it was enciphered (one byte),
- its length, where the opcode has one that varies (one byte or two),
- its content.

The login and what the server answers to it are not part of it. The client
begins as if it had just been let in.

## The clock

The client asks `Replay.Next` for each step, on the goroutine of the game:

| Step | What the client does |
|---|---|
| `StepLoop` | one loop of the game: 20 ms of the recording |
| `StepDraw` | draws a picture, waits for the next one (50 a second at most), and asks again |
| `StepRestart` | goes back to the beginning; packets not handled yet are dropped |

`Next` writes the packets of the 20 ms that follow before it says `StepLoop`. So:

- **as it was**: as many `StepLoop` as real time has passed, then `StepDraw`;
- **twice as fast**: the same with real time doubled;
- **standing still**: `StepDraw` only;
- **forward to a place**: `StepLoop` until the place is reached, with a
  `StepDraw` every 50 ms or so, because a browser does nothing else while the
  client is at work; `Quiet` for as long as it lasts;
- **back to a place**: `StepRestart`, then forward.

After `StepRestart` the client is as after a logout and a new login: what an
interface was told and nothing takes back (a colour, a text) is still there.
The last picture stays under "Loading - please wait." until the map is there
again, and what is the client's own chance and no part of the recording differs
each time: the camera wanders by a little, and the minimap has slightly other
colours.
Who wants the picture to be exact begins with a new client instead.

Waiting for data is standing still: say `StepDraw` until it is there. There is
nothing to say at the end of the recording, the last picture stays.

```go
package main

import (
	"syscall/js"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client"
	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
	"github.com/zsrv/goscape-client/pkg/jagex2/launch"
)

const loop = 20 * time.Millisecond

// packet is one that the server sent, at so long after the beginning.
type packet struct {
	at   time.Duration
	data []byte
}

type viewer struct {
	replay  *client.Replay
	packets []packet // all that have been fetched so far
	next    int      // the first one that the client has not been given

	shown time.Duration // the recording's time that the client has reached
	want  time.Duration // and the one it is to reach
	last  time.Time     // when want was set
	speed float64       // 0 stands still
	began time.Time     // when the loops before the next picture began
}

// step is the client's Replay.Next.
func (v *viewer) step(c *client.Client) client.Step {
	now := time.Now()
	if v.began.IsZero() { // the first step, or after a picture
		if !v.last.IsZero() {
			v.want += time.Duration(float64(now.Sub(v.last)) * v.speed)
		}
		v.began, v.last = now, now
	}
	if v.want < v.shown { // sought backwards
		v.shown, v.next = 0, 0
		return client.StepRestart
	}
	v.replay.Quiet = v.want-v.shown > time.Second
	if v.shown+loop > v.want || now.Sub(v.began) > 50*time.Millisecond || !v.fetched(v.shown+loop) {
		v.began = time.Time{}
		return client.StepDraw
	}
	v.shown += loop
	for v.next < len(v.packets) && v.packets[v.next].at <= v.shown {
		_, _ = v.replay.Write(v.packets[v.next].data)
		v.next++
	}
	return client.StepLoop
}

func main() {
	v := &viewer{speed: 1}
	v.replay = &client.Replay{Next: v.step}
	// … fetch the packets, and let the page's buttons set v.speed and v.want …
	loc := js.Global().Get("location")
	launch.Run(launch.Options{
		NodeID: 10, Members: true,
		Replay:          v.replay,
		OndemandBaseURL: loc.Get("origin").String() + "/files/291",
		Transport:       clientextras.TransportWSS, // the on-demand files of 244 and later
		Host:            loc.Get("hostname").String(),
		WorldPort:       443,
		WSPath:          "/files/291/",
	})
}
```

`v.fetched` is the viewer's own: whether everything up to that time is there.
This one runs to catch up once it is; one that should rather stop and go on
holds `v.want` meanwhile.
In a browser all of this runs on one thread, so the callbacks that receive data
and press buttons need no lock.

`Next` gets the client, whose state is open to it: `c.InGame` is false after the
recorded player's logout, and after a fault that something in the recording
caused (the client writes it to its log; `StepRestart` begins again),
`c.SceneState` is 2 once the map around the player is
there (1 while its files are on their way), `c.OrbitCameraPitch` and
`c.OrbitCameraYaw` can be set to what the player's client said of its camera,
`c.SideTab`
(`c.SelectedTab` up to 245.2) is the open tab.

## The files it needs

A recording does not hold the game's files, so the client fetches them as any
client does, and they have to be those of the recorded world's content:

| Revision | Under `OndemandBaseURL` | Over the connection that `Transport`, `Host`, `WorldPort` and `WSPath` name |
|---|---|---|
| 225 | `/crc…`, the archives (`/title<crc>` and so on), the songs, `/SCC1_Florestan.sf2`, and `/maps/<name>` for the maps, which the recorded player's client already had | nothing |
| 244 and later | `/crc…`, the archives, `/SCC1_Florestan.sf2` | the on-demand protocol (a connection whose first byte is 15): models, animations, songs, maps |

The HTTP side and the WebSocket of a goscape server of that revision give out
exactly this, so the simplest source is such a server behind a path of the
page's own origin. An embedder that has the files itself can set `Transport` to
`TransportInProc` and answer in `DialInProc` instead; it is asked for the port
`WorldPort` for the on-demand files, and from 274 on first for 43595, which it
refuses.

What is in the browser's database is kept for each revision by itself
(`goscape-291`).
