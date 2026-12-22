// release-sign generates offline publisher keys and signs immutable CI artifacts.
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"xiaoheiplay/internal/pkg/release"
)

func must(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func main() {
	args := os.Args[1:]
	if len(args) == 2 && args[0] == "generate" {
		pub, key, e := ed25519.GenerateKey(nil)
		must(e)
		f, e := os.OpenFile(args[1], os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		must(e)
		_, e = fmt.Fprintln(f, base64.StdEncoding.EncodeToString(key.Seed()))
		must(e)
		must(f.Close())
		fmt.Println(base64.StdEncoding.EncodeToString(pub))
		return
	}
	if len(args) == 2 && args[0] == "verify" {
		path := args[1]
		pub, err := base64.StdEncoding.DecodeString(os.Getenv("UPDATE_PUBLIC_KEY"))
		must(err)
		data, err := os.ReadFile(path)
		must(err)
		sum, err := os.ReadFile(path + ".sha256")
		must(err)
		sig, err := os.ReadFile(path + ".sig")
		must(err)
		must(release.Verify(pub, filepath.Base(path), data, sum, sig))
		fmt.Println("Verified", filepath.Base(path))
		return
	}
	tag := os.Getenv("RELEASE_TAG")
	if !release.Allowed(tag, "beta") {
		log.Fatal("expected vX.Y.Z or vX.Y.Z-beta.N")
	}
	if len(args) == 1 && args[0] == "channel" {
		fmt.Println(release.Parse(tag).Prerelease() != "")
		return
	}
	raw, e := base64.StdEncoding.DecodeString(os.Getenv("UPDATE_SIGNING_KEY"))
	if e != nil || len(raw) != ed25519.SeedSize {
		log.Fatal("invalid signing seed")
	}
	key := ed25519.NewKeyFromSeed(raw)
	if base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)) != os.Getenv("UPDATE_PUBLIC_KEY") {
		log.Fatal("publisher key mismatch")
	}
	if len(args) == 0 {
		log.Fatal("no packages")
	}
	for _, path := range args {
		name := filepath.Base(path)
		if !strings.HasPrefix(name, "xiaoheifs-"+tag+"-") || !strings.HasSuffix(name, ".zip") {
			log.Fatal("wrong artifact name")
		}
		b, e := os.ReadFile(path)
		must(e)
		sum := release.Checksum(name, b)
		sig := ed25519.Sign(key, release.SignedMessage(sum))
		must(release.Verify(key.Public().(ed25519.PublicKey), name, b, sum, sig))
		must(os.WriteFile(path+".sha256", sum, 0644))
		must(os.WriteFile(path+".sig", sig, 0644))
	}
}
