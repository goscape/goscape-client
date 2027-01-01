//go:build js

package signlink

import (
	"errors"
	"net"
	"syscall/js"
	"time"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
)

// dialTCP cannot work in a browser (no raw sockets). OpenSocket should never
// reach it once ConfigureTransport has run, but if it does, fail loudly rather
// than hang.
func dialTCP(host string, port int, timeout time.Duration) (net.Conn, error) {
	return nil, errors.New("signlink: browser build requires a ws:// or wss:// origin (raw TCP is unavailable)")
}

// ConfigureTransport takes the addresses of the game server and of the game's
// files from window.location: both are the page's own origin. Called once, before
// any connection attempt. Connecting back to the origin (rather than to a 43594
// TCP port) matches Client-TS and avoids mixed content under HTTPS and CORS.
//
// A browser has no raw TCP, so that transport, the default, stands for "nothing
// chosen". Whoever chose another one has given the addresses too, and they stay:
// a page that shows clients of several revisions needs a path for each.
func ConfigureTransport() {
	if clientextras.Transport != clientextras.TransportTCP {
		return
	}
	// window.location is spec-guaranteed in a browser window; hostname, port,
	// and protocol are always present string properties (port is "" on the
	// scheme's default port, which resolveWSTarget maps to 80/443).
	loc := js.Global().Get("location")
	hostname := loc.Get("hostname").String()
	portStr := loc.Get("port").String()
	protocol := loc.Get("protocol").String()

	kind, host, port := resolveWSTarget(hostname, portStr, protocol)
	clientextras.Transport = kind
	clientextras.Host = host
	clientextras.WorldPort = port
	clientextras.WSPath = "/"
	clientextras.OndemandBaseURL = loc.Get("origin").String()
}
