package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pluginv1 "xiaoheiplay/plugin/v1"
)

func TestFinanceAuthRejectionStopsRetries(t *testing.T) {
	for _, tt := range []struct {
		name, account string
		hint          bool
	}{
		{"short", "test@x.invalid", false},
		{"long", "long-email@example.invalid", true},
		{"multibyte", "测试用户123456789", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			attempts := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/zjmf_api_login" || r.PostFormValue("username") != tt.account {
					t.Error("unexpected request")
				}
				attempts++
				fmt.Fprint(w, `{"status":400,"msg":"do-not-echo"}`)
			}))
			defer s.Close()
			a := automationServer{core: &coreServer{cfg: config{Mode: "zjmf", BaseURL: s.URL, Account: tt.account, APIPassword: "fixture-secret", Retry: 3, EnableCatalog: true}}}
			_, err := a.ListAreas(t.Context(), &pluginv1.Empty{})
			if err == nil || attempts != 1 {
				t.Fatalf("expected one rejected login, got %d", attempts)
			}
			msg := err.Error()
			if !strings.Contains(msg, "400") || strings.Contains(msg, "4–20") != tt.hint {
				t.Error("missing or misleading diagnostic")
			}
			for _, v := range []string{"do-not-echo", tt.account, "fixture-secret"} {
				if strings.Contains(msg, v) {
					t.Error("response or credentials leaked")
				}
			}
		})
	}
}
