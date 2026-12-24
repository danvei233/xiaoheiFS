package release

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"io/fs"
	"runtime"
	"strings"
	"time"

	su "github.com/creativeprojects/go-selfupdate"
	"xiaoheiplay/internal/domain"
)

const maxPackage = 384 << 20
const MaxBinary = 192 << 20

// Bump when a migration is incompatible with a previous executable.
// Older processes cannot install across this boundary, even with a valid publisher.
const Epoch = "xhfs-schema-1"

var PublicKey string

func Key() ed25519.PublicKey {
	b, e := base64.StdEncoding.DecodeString(PublicKey)
	if e != nil || len(b) != ed25519.PublicKeySize {
		return nil
	}
	return b
}
func SignedMessage(sum []byte) []byte { return append([]byte("xiaoheiFS/"+Epoch+"\n"), sum...) }
func Checksum(name string, data []byte) []byte {
	return []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(data), name))
}
func Verify(key ed25519.PublicKey, name string, data, sum, sig []byte) error {
	if len(key) != ed25519.PublicKeySize || !bytes.Equal(Checksum(name, data), sum) || !ed25519.Verify(key, SignedMessage(sum), sig) {
		return domain.ErrUpdateSignature
	}
	return nil
}
func Extract(data []byte, name string) ([]byte, error) {
	return ExtractFor(data, name, runtime.GOOS, runtime.GOARCH)
}

// ExtractFor applies the updater's checks when signing cross-platform releases.
func ExtractFor(data []byte, name, system, arch string) ([]byte, error) {
	if len(data) > maxPackage {
		return nil, domain.ErrUpdateArchive
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) > 4096 {
		return nil, domain.ErrUpdateArchive
	}
	exe := "server"
	if system == "windows" {
		exe += ".exe"
	}
	found := false
	var total uint64
	for _, f := range z.File {
		if !fs.ValidPath(f.Name) || strings.ContainsAny(f.Name, "\\:\x00") || !f.Mode().IsRegular() || f.UncompressedSize64 > MaxBinary {
			return nil, domain.ErrUpdateArchive
		}
		total += f.UncompressedSize64
		if total > 1536<<20 {
			return nil, domain.ErrUpdateArchive
		}
		if strings.EqualFold(f.FileInfo().Name(), exe) {
			if found || f.Name != exe {
				return nil, domain.ErrUpdateArchive
			}
			found = true
		}
	}
	if !found {
		return nil, domain.ErrUpdateArchive
	}
	r, e := su.DecompressCommand(bytes.NewReader(data), name, "server", system, arch)
	if e != nil {
		return nil, domain.ErrUpdateArchive
	}
	if c, ok := r.(io.Closer); ok {
		defer c.Close()
	}
	b, e := io.ReadAll(io.LimitReader(r, MaxBinary+1))
	if e != nil || len(b) == 0 || len(b) > MaxBinary {
		return nil, domain.ErrUpdateArchive
	}
	return b, nil
}

type Progress func(stage, source string, received, total int64)
type counter struct {
	n    int64
	tick func(int64)
}

func (c *counter) Write(p []byte) (int, error) { c.n += int64(len(p)); c.tick(c.n); return len(p), nil }
func (c candidate) fetch(ctx context.Context, ext string, limit int64, tick func(int64)) ([]byte, error) {
	a := *c.file
	a.AssetURL += ext
	r, e := c.source.DownloadReleaseAsset(ctx, &a, a.AssetID)
	if e != nil {
		return nil, e
	}
	defer r.Close()
	var input io.Reader = io.LimitReader(r, limit+1)
	if tick != nil {
		input = io.TeeReader(input, &counter{tick: tick})
		// A package can be large. Avoid growing and copying multiple buffers.
		b := make([]byte, limit+1)
		n, err := io.ReadFull(input, b)
		if err != io.ErrUnexpectedEOF || int64(n) != limit {
			return nil, domain.ErrUpdateSource
		}
		return b[:n], nil
	}
	b, e := io.ReadAll(input)
	if e != nil || int64(len(b)) > limit {
		return nil, domain.ErrUpdateSource
	}
	return b, nil
}
func (c candidate) download(ctx context.Context, key ed25519.PublicKey, report Progress) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	size := int64(c.file.AssetByteSize)
	report("download", c.name, 0, size)
	sum, e := c.fetch(ctx, ".sha256", 512, nil)
	if e != nil {
		return nil, e
	}
	sig, e := c.fetch(ctx, ".sig", 128, nil)
	if e != nil {
		return nil, e
	}
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, SignedMessage(sum), sig) {
		return nil, domain.ErrUpdateSignature
	}
	data, e := c.fetch(ctx, "", size, func(n int64) { report("download", c.name, n, size) })
	if e != nil || int64(len(data)) != size {
		return nil, domain.ErrUpdateSource
	}
	report("verify", c.name, size, size)
	if err := Verify(key, c.file.AssetName, data, sum, sig); err != nil {
		return nil, err
	}
	report("extract", c.name, size, size)
	return Extract(data, c.file.AssetName)
}
func (v Version) Download(ctx context.Context, key ed25519.PublicKey, report Progress) ([]byte, error) {
	var reasons []string
	for _, c := range v.candidates {
		b, err := c.download(ctx, key, report)
		if err == nil {
			return b, nil
		}
		reasons = append(reasons, c.name+" "+err.Error())
		if ctx.Err() != nil {
			break
		}
	}
	return nil, fmt.Errorf("%w %s", domain.ErrRelease, strings.Join(reasons, " / "))
}
