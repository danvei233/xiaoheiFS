package main

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"xiaoheiplay/internal/app/shared"
)

// Restrict the optional live check at the transport layer. Never invoke cart
// mutation, order, payment, host or control endpoints from a test run.
type readOnlyTransport struct {
	origin string
	auth   bool
}

func (g readOnlyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	allowed := false
	switch r.URL.Path {
	case "/cart/get_product_config", "/api/product/prodetail":
		allowed = r.Method == http.MethodGet
	case "/cart/get_total":
		allowed = r.Method == http.MethodPost
	case "/zjmf_api_login":
		allowed = g.auth && r.Method == http.MethodPost
	case "/user_info", "/cart/credit":
		allowed = g.auth && r.Method == http.MethodGet
	}
	if !allowed || r.URL.Scheme != "https" || r.URL.Host != g.origin || r.URL.User != nil || (!g.auth && r.Header.Get("Authorization") != "") {
		return nil, fmt.Errorf("request outside read-only check")
	}
	return http.DefaultTransport.RoundTrip(r)
}

// TestFinanceReadOnly is opt-in and intended for a single, known dcimcloud
// product. With no private config, only the public pricing endpoints run.
func TestFinanceReadOnly(t *testing.T) {
	if os.Getenv("ZJMF_READ_ONLY") != "1" {
		t.Skip("live upstream check disabled")
	}
	root, err := url.Parse(os.Getenv("ZJMF_ORIGIN"))
	if err != nil || root.Scheme != "https" || root.Host == "" || root.User != nil || root.Path != "" || root.RawQuery != "" || root.Fragment != "" {
		t.Fatal("ZJMF_ORIGIN must be an HTTPS origin")
	}
	pid, err := strconv.ParseInt(os.Getenv("ZJMF_PID"), 10, 64)
	if err != nil || pid <= 0 {
		t.Fatal("select a product ID")
	}
	image, err := strconv.ParseInt(os.Getenv("ZJMF_IMAGE"), 10, 64)
	if err != nil || image <= 0 {
		t.Fatal("select a finance image sub ID")
	}
	expected, err := strconv.ParseInt(os.Getenv("ZJMF_PRICE_CENTS"), 10, 64)
	if err != nil || expected <= 0 {
		t.Fatal("set expected price in cents")
	}

	c := NewClient(root.String(), "", "", pid, "monthly", "", "", nil, nil, nil, true, false, 20*time.Second)
	c.finance = true
	path := os.Getenv("ZJMF_PRIVATE_CONFIG")
	c.http.Transport = readOnlyTransport{origin: root.Host, auth: path != ""}
	ctx := t.Context()
	token := ""
	if path != "" {
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
			t.Fatal("expected an owner-only private file")
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal("cannot read private config")
		}
		cfg, err := parseConfigWithDefaults(string(raw))
		if err != nil || cfg.Mode != "zjmf" || cfg.BaseURL != root.String() || cfg.ExpectedClientID <= 0 || cfg.ProductID != pid || cfg.Account == "" || cfg.APIPassword == "" || cfg.EnableCreateHost != nil && *cfg.EnableCreateHost {
			t.Fatal("private config must bind the same origin, account, customer ID and product, with purchases disabled")
		}
		c.account, c.apiPassword, c.expectedClientID = cfg.Account, cfg.APIPassword, cfg.ExpectedClientID
		b, err := c.financeBalance(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if b.code != "CNY" || b.cents < expected {
			t.Fatal("unexpected currency or insufficient balance")
		}
		t.Log("verified account and sufficient CNY balance")
		token = c.session.token
	}
	var config fields
	var currency int64
	for _, q := range []struct {
		path string
		args fields
	}{
		{"/cart/get_product_config", fields{"pid": pid}},
		{"/api/product/prodetail", fields{"pids": []any{pid}}},
	} {
		r, err := c.financeRequest(ctx, q.path, q.args, token)
		if err != nil || toInt64(r["status"]) != 200 {
			t.Fatalf("%s: product unavailable", q.path)
		}
		d, err := productEnvelope(payload(r), pid)
		if err != nil || toString(toMap(d["products"])["type"]) != "dcimcloud" {
			t.Fatal("unexpected product")
		}
		images, keys := financeImages(d)
		if keys[image] == "" {
			t.Fatal("image not selectable")
		}
		req := shared.AutomationCreateHostRequest{PackageID: pid, LineID: pid, ImageID: image}
		opts, err := c.purchaseOptions(d, req)
		if err != nil {
			t.Fatal(err)
		}
		opts[keys[image]] = image
		if config != nil && !reflect.DeepEqual(config, opts) {
			t.Fatal("catalog endpoints disagree on options")
		}
		curr := toInt64(financePricing(d)["currency"])
		if curr <= 0 || currency != 0 && curr != currency {
			t.Fatal("catalog currency mismatch")
		}
		currency = curr
		config = opts
		t.Logf("%s PID %d, %d images, %d options", q.path, pid, len(images), len(opts))
	}
	r, err := c.financeRequest(ctx, "/cart/get_total", fields{"pid": pid, "qty": 1, "currencyid": currency, "configoption": config, "billingcycle": "monthly"}, token)
	if err != nil || toInt64(r["status"]) != 200 {
		t.Fatal("quote unavailable")
	}
	product := toMap(r["products"])
	cents, e := amountCents(product["total"])
	if e != nil || toString(toMap(r["currency"])["code"]) != "CNY" || toString(product["billingcycle"]) != "monthly" || cents != expected {
		t.Fatal("price, currency or cycle mismatch")
	}
	t.Logf("verified monthly total %d CNY cents", cents)
}
