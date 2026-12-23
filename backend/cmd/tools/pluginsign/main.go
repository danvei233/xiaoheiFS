// pluginsign never generates credentials as a side effect of signing.
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"xiaoheiplay/internal/pkg/plugintrust"
)

func must(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func main() {
	dir := flag.String("dir", "", "category/plugin_id directory")
	generate := flag.String("generate", "", "offline only: new seed path")
	flag.Parse()
	if *generate != "" && *dir == "" {
		pub, k, e := ed25519.GenerateKey(nil)
		must(e)
		f, e := os.OpenFile(*generate, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		must(e)
		_, e = fmt.Fprintln(f, base64.StdEncoding.EncodeToString(k.Seed()))
		must(e)
		must(f.Close())
		fmt.Println(base64.StdEncoding.EncodeToString(pub))
		return
	}
	seed, e := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("PLUGIN_SIGNING_KEY")))
	if *dir == "" || *generate != "" || e != nil || len(seed) != 32 {
		log.Fatal("require -dir and PLUGIN_SIGNING_KEY (base64 32-byte seed)")
	}
	key := ed25519.NewKeyFromSeed(seed)
	cs, e := plugintrust.Scan(*dir)
	must(e)
	cs.KeyID = plugintrust.Digest(key.Public().(ed25519.PublicKey))[:16]
	b, e := json.Marshal(cs)
	must(e)
	must(os.WriteFile(filepath.Join(*dir, "checksums.json"), b, 0644))
	must(os.WriteFile(filepath.Join(*dir, "signature.sig"), ed25519.Sign(key, b), 0644))
}
