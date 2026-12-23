//go:build host_integration

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/plugin-demo/compat"
	"xiaoheiplay/plugin-demo/compat/zjmf358"
)

// Only an explicit flag opts into running code from a trusted local PHP checkout.
var turaDir = flag.String("tura358", "", "absolute path to trusted TuraIDC fixture sources")

type exchange358 struct {
	method, path, auth string
	query, form        url.Values
}

func recorded358(t *testing.T, credit int, run func(string)) []exchange358 {
	t.Helper()
	var calls []exchange358
	var mu sync.Mutex
	fixture := zjmf358.New(credit)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		mu.Lock()
		calls = append(calls, exchange358{r.Method, r.URL.Path, r.Header.Get("Authorization"), r.URL.Query(), r.PostForm})
		mu.Unlock()
		fixture.ServeHTTP(w, r)
	}))
	defer srv.Close()
	run(srv.URL)
	mu.Lock()
	defer mu.Unlock()
	return append([]exchange358(nil), calls...)
}

func runFinance358(t *testing.T, addr string, canRenew bool) {
	t.Helper()
	ctx := t.Context()
	enabled := true
	core := &coreServer{cfg: config{Mode: "zjmf", Profile: "module", BaseURL: addr, Account: "agent", APIPassword: compat.Secret, CancelReason: "test", EnableCreateHost: &enabled}}
	c, err := core.newClient()
	if err != nil {
		t.Fatal(err)
	}
	host, err := c.CreateHost(ctx, shared.AutomationCreateHostRequest{LineID: 81, PackageID: 81, ImageID: 14, HostName: "fixture", SysPwd: compat.Password, ExpireTime: time.Now().AddDate(0, 1, 0)})
	if err != nil || host.HostID != 42 {
		t.Fatal(host, err)
	}
	due := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	inspect := func(state int) {
		info, e := c.GetHostInfo(ctx, 42)
		if e != nil || info.ExpireAt == nil || !info.ExpireAt.Equal(due) || info.State != state || info.RemoteIP != "192.0.2.42" {
			t.Fatalf("expected state %d, due %v, got state %d, due %v, err %v", state, due, info.State, info.ExpireAt, e)
		}
	}
	inspect(2)
	if err = c.ShutdownHost(ctx, 42); err != nil {
		t.Fatal(err)
	}
	inspect(3)
	if err = c.StartHost(ctx, 42); err != nil {
		t.Fatal(err)
	}
	if err = c.RebootHost(ctx, 42); err != nil {
		t.Fatal(err)
	}
	if err = c.ResetOSPassword(ctx, 42, compat.Password); err != nil {
		t.Fatal(err)
	}
	if err = c.ResetOS(ctx, 42, 14, compat.Password); err != nil {
		t.Fatal(err)
	}
	if link, e := c.GetVNCURL(ctx, 42); e != nil || link != "https://console.example.invalid/vnc" {
		t.Fatal("VNC mismatch", e)
	}
	// RenewHost reads the current due date and power before requesting an invoice.
	next := due.AddDate(0, 1, 0)
	err = c.RenewHost(ctx, 42, next)
	if (err == nil) != canRenew {
		t.Fatalf("renewal credit check: %v", err)
	}
	if canRenew {
		due = next
	}
	inspect(2)
	if err = c.DeleteHost(ctx, 42); err != nil {
		t.Fatal(err)
	}
}

func TestTura358(t *testing.T) {
	for _, credit := range []int{2100, 1050} {
		t.Run(fmt.Sprintf("credit_%d", credit), func(t *testing.T) {
			canRenew := credit >= 2100
			goCalls := recorded358(t, credit, func(addr string) { runFinance358(t, addr, canRenew) })
			if *turaDir == "" {
				t.Log("Go simulator checks only. Pass -args -tura358=<trusted-dir> for live PHP comparison.")
				return
			}
			phpCalls := recorded358(t, credit, func(addr string) {
				port := strings.TrimPrefix(addr, "http://127.0.0.1:")
				cmd := exec.CommandContext(t.Context(), "php", "-n", "../../compat/capture.php", *turaDir, "--local-358", port)
				output, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("PHP fixture: %v: %s", err, output)
				}
				var result struct {
					ID, Invoice, Check, Cancel      int
					Initial, Stopped, Running, Link string
					Paid                            bool
					Before, After                   int64
				}
				if err = json.Unmarshal(output, &result); err != nil {
					t.Fatal(err)
				}
				due := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
				if result.ID != 42 || result.Invoice != 99 || result.Initial != "on" || result.Stopped != "off" || result.Running != "on" || result.Link != "https://console.example.invalid/vnc" || result.Cancel != 200 || result.Before != due.Unix() {
					t.Fatal("unexpected TuraIDC lifecycle result")
				}
				wantCheck := 1001
				if canRenew {
					wantCheck = 1000
					due = due.AddDate(0, 1, 0)
				}
				if result.After != due.Unix() || result.Check != wantCheck || !result.Paid {
					t.Fatal("reference renewal behavior changed, review comparison")
				}
				t.Logf("PHP check_order=%d paid=%t, due date advanced=%t, Go renewal accepted=%t", result.Check, result.Paid, result.After > result.Before, canRenew)
			})
			// Tura pays a renewal via /pay, checks /check_order and re-reads the
			// host. Xiaohei applies credit once. Compare every other request in order.
			i := 0
			for i < len(goCalls) && goCalls[i].path != "/host/renew" {
				i++
			}
			i++
			if len(goCalls) != i+4 || len(phpCalls) != i+6 || goCalls[i].path != "/apply_credit" || phpCalls[i].path != "/pay" || phpCalls[i+1].path != "/check_order" || phpCalls[i+2].path != "/host/header" {
				t.Fatalf("unexpected renewal sequence (Go %d, PHP %d, prefix %d)", len(goCalls), len(phpCalls), i)
			}
			for n, g := range goCalls {
				if n == i {
					continue
				}
				j := n
				if n > i {
					j += 2
				}
				if !reflect.DeepEqual(g, phpCalls[j]) {
					t.Errorf("request %d differs: Go %s, PHP %s", n+1, g.path, phpCalls[j].path)
				}
			}
			t.Logf("compared %d shared requests, Go %d total, PHP %d total", len(goCalls)-1, len(goCalls), len(phpCalls))
		})
	}
}
