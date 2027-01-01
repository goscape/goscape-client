//go:build js

package signlink

import (
	"syscall/js"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/client/clientextras"
)

// TestConfigureTransport: a client in a browser talks to the server of its page,
// unless whoever embeds it said where else to go.
func TestConfigureTransport(t *testing.T) {
	type addresses struct {
		transport   clientextras.TransportKind
		host        string
		port        int
		path, files string
	}
	get := func() addresses {
		return addresses{clientextras.Transport, clientextras.Host, clientextras.WorldPort, clientextras.WSPath, clientextras.OndemandBaseURL}
	}
	set := func(a addresses) {
		clientextras.Transport, clientextras.Host, clientextras.WorldPort = a.transport, a.host, a.port
		clientextras.WSPath, clientextras.OndemandBaseURL = a.path, a.files
	}
	old := get()
	t.Cleanup(func() { set(old); js.Global().Delete("location") })
	js.Global().Set("location", map[string]any{
		"hostname": "play.example", "port": "", "protocol": "https:", "origin": "https://play.example",
	})

	set(addresses{transport: clientextras.TransportTCP, host: "127.0.0.1", port: 43594})
	ConfigureTransport()
	if got, want := get(), (addresses{clientextras.TransportWSS, "play.example", 443, "/", "https://play.example"}); got != want {
		t.Errorf("with nothing given: %+v, want the page's, %+v", got, want)
	}

	given := addresses{clientextras.TransportWS, "other.example", 81, "/291", "http://other.example/291"}
	set(given)
	ConfigureTransport()
	if got := get(); got != given {
		t.Errorf("with %+v given: %+v", given, got)
	}
}
