package upgrader

import (
	"bytes"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// The same executable acts as an independent guard and as a small health server.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == Flag {
		if RunWatch() != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	if addr := os.Getenv("XH_TEST_WATCH_ADDR"); addr != "" {
		time.AfterFunc(12*time.Second, func() { os.Exit(0) })
		http.HandleFunc(HealthPath, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"Version":%q,"Ready":true,"PID":%d}`, os.Getenv("XH_TEST_VERSION"), os.Getpid())
		})
		http.HandleFunc("/stop", func(w http.ResponseWriter, r *http.Request) { os.Exit(0) })
		_ = http.ListenAndServe(addr, nil)
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func TestGuard(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("native process integration")
	}
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprintf("fail_%t", fail), func(t *testing.T) {
			t.Setenv("XH_SYSTEMD_UNIT", "")
			t.Setenv("INVOCATION_ID", "")
			self, _ := os.Executable()
			old, err := binary(self)
			if err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(t.TempDir(), "server")
			if runtime.GOOS == "windows" {
				target += ".exe"
			}
			if err = os.WriteFile(target, old, 0755); err != nil {
				t.Fatal(err)
			}
			if msg := Blocked(target); msg != "" {
				t.Skip(msg)
			}
			dir := Dir(target)
			l, err := Acquire(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer l.Unlock()
			if _, err = Acquire(dir); err == nil {
				t.Fatal("accepted concurrent install")
			}
			j := Job{From: "v1.0.0", To: "v1.1.0", ID: "task-123", State: "preparing"}
			folder := filepath.Join(dir, j.ID)
			if err = os.Mkdir(folder, 0700); err != nil {
				t.Fatal(err)
			}
			if err = Save(dir, j); err != nil {
				t.Fatal(err)
			}
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			addr := ln.Addr().String()
			ln.Close()
			next := append(bytes.Clone(old), 1)
			want, version, expected := "success", j.To, next
			if fail {
				next = []byte("invalid executable")
				want, version, expected = "restored", j.From, old
			}
			t.Setenv("XH_TEST_WATCH_ADDR", addr)
			t.Setenv("XH_TEST_VERSION", version)
			if err = Prepare(target, addr, j, next); err != nil {
				t.Fatal(err)
			}
			l.Unlock()
			defer func() {
				c := http.Client{Timeout: time.Second}
				if r, e := c.Get("http://" + addr + "/stop"); e == nil {
					r.Body.Close()
				}
			}()
			if !wait(22*time.Second, func() bool { h := Status(dir); return len(h) == 1 && h[0].State == want && !Busy(dir) }) {
				t.Fatal(Status(dir))
			}
			got, err := binary(target)
			if err != nil || !bytes.Equal(got, expected) {
				t.Fatal("wrong active binary", err)
			}
			b, tag, err := Backup(dir, j.ID)
			if err != nil || !bytes.Equal(old, b) || tag != j.From {
				t.Fatal(err, tag)
			}
			if err = os.WriteFile(filepath.Join(folder, "previous"), []byte("modified"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, _, err = Backup(dir, j.ID); err == nil {
				t.Fatal("tampered backup accepted")
			}
		})
	}
}
func TestInvalidDigest(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "server")
	os.WriteFile(f, []byte("old"), 0755)
	if Apply(f, filepath.Join(dir, "backup"), []byte("new"), hash([]byte("different"))) == nil {
		t.Fatal("unverified replacement")
	}
	if b, _ := os.ReadFile(f); string(b) != "old" {
		t.Fatal("old executable lost")
	}
}
