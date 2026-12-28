package pluginproc

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/go-plugin"
)

var handshake = plugin.HandshakeConfig{ProtocolVersion: 1, MagicCookieKey: "XH_PLUGIN_TEST", MagicCookieValue: "child"}

func TestHelperProcess(t *testing.T) {
	if os.Getenv(handshake.MagicCookieKey) != "child" {
		return
	}
	plugin.Serve(&plugin.ServeConfig{HandshakeConfig: handshake, Plugins: plugin.PluginSet{}})
	os.Exit(0)
}

func helper() *plugin.ClientConfig {
	return &plugin.ClientConfig{HandshakeConfig: handshake, Cmd: exec.Command(os.Args[0], "-test.run=^TestHelperProcess$"), Plugins: plugin.PluginSet{}}
}

func TestShutdownOnlyOwnedChildren(t *testing.T) {
	var other Pool
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	defer other.Close(ctx)

	independent, _, err := other.Open(helper())
	if err != nil {
		t.Fatal(err)
	}
	for cycle := 0; cycle < 3; cycle++ {
		var group Pool
		var clients []*Client
		for i := 0; i < 3; i++ {
			c, _, err := group.Open(helper())
			if err != nil {
				t.Fatal(err)
			}
			clients = append(clients, c)
		}
		var wg sync.WaitGroup
		wg.Add(1)
		go func() { defer wg.Done(); clients[0].Kill() }()
		if err := group.Close(ctx); err != nil {
			t.Fatal(err)
		}
		wg.Wait()
		for _, c := range clients {
			if !c.Exited() {
				t.Fatal("orphan child")
			}
		}
		if len(group.live) != 0 {
			t.Fatal("retained dead client")
		}
		if _, _, err := group.Open(helper()); !errors.Is(err, context.Canceled) {
			t.Fatal("new launch after close", err)
		}
		if independent.Exited() {
			t.Fatal("stopped unrelated child")
		}
	}
}
