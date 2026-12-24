// release-sign generates offline publisher keys and signs immutable CI artifacts.
package main

import (
	"bytes"
	"crypto/ed25519"
	"debug/buildinfo"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"xiaoheiplay/internal/domain"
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
	public := os.Getenv("UPDATE_PUBLIC_KEY")
	key, e := signingKey(os.Getenv("UPDATE_SIGNING_KEY"), public)
	must(e)
	if len(args) == 1 && args[0] == "check" {
		return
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
		must(checkBundle(name, tag, public, b))
		sum := release.Checksum(name, b)
		sig := ed25519.Sign(key, release.SignedMessage(sum))
		must(release.Verify(key.Public().(ed25519.PublicKey), name, b, sum, sig))
		must(os.WriteFile(path+".sha256", sum, 0644))
		must(os.WriteFile(path+".sig", sig, 0644))
	}
}

func signingKey(seed, public string) (ed25519.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(seed)
	if err != nil || len(raw) != ed25519.SeedSize {
		return nil, domain.ErrUpdateSignature
	}
	key := ed25519.NewKeyFromSeed(raw)
	if base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)) != public {
		return nil, domain.ErrUpdateSignature
	}
	return key, nil
}

// Check the artifact itself before authorizing it with the publisher key.
// Cross-compiled executables are inspected, never executed.
func checkBundle(name, tag, public string, data []byte) error {
	platform := strings.TrimSuffix(strings.TrimPrefix(name, "xiaoheifs-"+tag+"-"), ".zip")
	switch platform {
	case "linux-amd64", "linux-arm64", "windows-amd64", "windows-arm64", "freebsd-amd64":
	default:
		return domain.ErrUpdateArchive
	}
	system, arch, _ := strings.Cut(platform, "-")
	if name != release.Package(tag, system, arch) {
		return domain.ErrUpdateArchive
	}
	exe, err := release.ExtractFor(data, name, system, arch)
	if err != nil {
		return err
	}
	info, err := buildinfo.Read(bytes.NewReader(exe))
	if err != nil || info.Path != "xiaoheiplay/cmd/server" {
		return domain.ErrUpdateArchive
	}
	cfg := map[string]string{}
	for _, v := range info.Settings {
		cfg[v.Key] = v.Value
	}
	if cfg["GOOS"] != system || cfg["GOARCH"] != arch || cfg["-tags"] != "xh_bundle" || !bytes.Contains(exe, []byte(tag+"\x00")) || !bytes.Contains(exe, []byte(public+"\x00")) {
		return domain.ErrUpdateArchive
	}
	return nil
}
