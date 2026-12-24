package plugins

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Explicit opt-in: this test runs only binaries matching the built-in publisher.
func TestPublisherHandshake(t *testing.T) {
	from := os.Getenv("MARKET_ASSETS")
	if from == "" {
		t.Skip("requires publisher releases")
	}
	files, _ := filepath.Glob(filepath.Join(from, "*-"+runtime.GOOS+"_"+runtime.GOARCH+".zip"))
	if len(files) == 0 {
		t.Fatal("no releases")
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			m := NewManager(filepath.Join(t.TempDir(), "plugins"), nil, nil, nil)
			z, e := os.Open(f)
			if e != nil {
				t.Fatal(e)
			}
			defer z.Close()
			p, e := InstallPackage(m.Root(), filepath.Base(f), z, nil)
			if e != nil || p.SignatureStatus != "official" {
				t.Fatal(e, p.SignatureStatus)
			}
			ent, e := ResolveEntry(p.PluginDir, p.Manifest)
			if e != nil {
				t.Fatal(e)
			}
			if e = os.Chmod(ent.EntryPath, 0755); e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cl, _, desc, e := m.dialCore(ctx, p.Category, p.PluginID)
			if cl != nil {
				defer cl.Kill()
			}
			if e != nil || desc == nil || !strings.EqualFold(desc.PluginId, p.PluginID) {
				t.Fatal(e)
			}
		})
	}
}
