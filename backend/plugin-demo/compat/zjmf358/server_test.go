package zjmf358

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestLedger(t *testing.T) {
	s := New(1050)
	// These routes deliberately give 1001 opposite meanings.
	post := func(path, body string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer fixture")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		var out struct{ Status int }
		if json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Status != want {
			t.Fatalf("%s: HTTP %d code %d, want %d", path, w.Code, out.Status, want)
		}
	}
	post("/cart/settle", "pos[0]=0&checkout=1", 406)
	post("/cart/add_to_shop", url.Values{"pid": {"81"}, "qty": {"1"}, "currencyid": {"3"}, "billingcycle": {"monthly"}, "host": {"test"}, "configoption[21]": {"14"}, "os[id]": {"14"}, "checkout": {"0"}}.Encode(), 200)
	post("/cart/settle", "pos[0]=0&checkout=1", 200)
	post("/check_order", "id=99", 1001)
	post("/apply_credit", "invoiceid=99&use_credit=1&enough=1", 1001)
	post("/check_order", "id=99", 1000)
	post("/apply_credit", "invoiceid=99&use_credit=1&enough=1", 400)
	post("/host/renew", "hostid=42&billingcycles=monthly", 200)
	post("/apply_credit", "invoiceid=100&use_credit=1&enough=1", 400)
	post("/check_order", "id=100", 1001)
}

func TestRejectUnexpectedRequests(t *testing.T) {
	for _, test := range []struct {
		method, path, auth string
		code               int
	}{
		{"GET", "/cart/all", "", http.StatusUnauthorized},
		{"GET", "/cart/clear", "Bearer fixture", http.StatusMethodNotAllowed},
		{"POST", "/unimplemented", "Bearer fixture", http.StatusNotFound},
		{"POST", "/cart/add_to_shop", "Bearer fixture", http.StatusUnsupportedMediaType},
	} {
		r := httptest.NewRequest(test.method, test.path, nil)
		r.Header.Set("Authorization", test.auth)
		w := httptest.NewRecorder()
		New(1050).ServeHTTP(w, r)
		if w.Code != test.code {
			t.Errorf("%s: %d", test.path, w.Code)
		}
	}
}
