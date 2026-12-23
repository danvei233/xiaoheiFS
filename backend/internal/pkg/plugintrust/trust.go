// Package plugintrust verifies plugin directories without executing their contents.
package plugintrust

import (
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
)

//go:embed author.pub
var author string

//go:embed index.pub
var Index string

//go:embed revoke.pub
var Revoke string

func Public(s string) ed25519.PublicKey {
	b, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	return b
}
func Digest(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

type Checksums struct {
	Algo     string            `json:"algo"`
	Files    map[string]string `json:"files"`
	Identity string            `json:"identity"`
	KeyID    string            `json:"key_id"`
}

func Scan(dir string) (Checksums, error) {
	dir = filepath.Clean(dir)
	c := Checksums{Algo: "sha256", Identity: filepath.Base(filepath.Dir(dir)) + "/" + filepath.Base(dir), Files: map[string]string{}}
	var size int64
	seen := map[string]bool{}
	err := filepath.WalkDir(dir, func(f string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(dir, f)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		lower := strings.ToLower(rel)
		size += info.Size()
		if seen[lower] || strings.ContainsAny(rel, ":\\") || !info.Mode().IsRegular() || size > 128<<20 || len(seen) >= 512 {
			return fmt.Errorf("插件文件类型、路径或大小不合法")
		}
		seen[lower] = true
		if rel == "signature.sig" || rel == "checksums.json" {
			if info.Size() > 256<<10 {
				return fmt.Errorf("签名文件过大")
			}
			return nil
		}
		in, e := os.Open(f)
		if e != nil {
			return e
		}
		defer in.Close()
		h := sha256.New()
		if _, e = io.Copy(h, in); e != nil {
			return e
		}
		c.Files[rel] = hex.EncodeToString(h.Sum(nil))
		return nil
	})
	if err == nil && c.Files["manifest.json"] == "" {
		err = fmt.Errorf("缺少清单")
	}
	return c, err
}
func Verify(dir string, local []ed25519.PublicKey) (string, error) {
	actual, e := Scan(dir)
	if e != nil {
		return "invalid", e
	}
	b, be := os.ReadFile(filepath.Join(dir, "checksums.json"))
	sig, se := os.ReadFile(filepath.Join(dir, "signature.sig"))
	if os.IsNotExist(be) && os.IsNotExist(se) {
		return "unsigned", nil
	}
	var cs Checksums
	if se != nil || be != nil || json.Unmarshal(b, &cs) != nil || cs.Algo != "sha256" || (cs.Identity != "" && cs.Identity != actual.Identity) {
		return "invalid", fmt.Errorf("签名清单无效或身份不符")
	}
	if !maps.Equal(actual.Files, cs.Files) {
		return "modified", fmt.Errorf("插件文件与签名清单不符")
	}
	if len(sig) != 64 {
		sig, _ = base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	}
	if len(sig) != 64 {
		return "invalid", fmt.Errorf("签名格式错误")
	}
	for i, k := range append([]ed25519.PublicKey{Public(author)}, local...) {
		if len(k) != 32 || cs.KeyID != "" && Digest(k)[:16] != cs.KeyID {
			continue
		}
		if ed25519.Verify(k, b, sig) {
			if i == 0 && cs.Identity == actual.Identity && cs.KeyID != "" {
				return "official", nil
			}
			return "local", nil
		}
		if cs.KeyID != "" {
			return "invalid", fmt.Errorf("签名验证失败")
		}
	}
	return "untrusted", fmt.Errorf("发布密钥未知")
}
func Author(s string) bool { return strings.TrimSpace(s) == strings.TrimSpace(author) }
