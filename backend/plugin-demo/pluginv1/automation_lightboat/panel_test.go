package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPanelTicketUsesInstanceCredentials(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.Header.Get("apikey") != "fixture" {
			t.Error("expected authenticated POST")
		}
		switch r.URL.Path {
		case "/index.php/api/cloud/hostinfo":
			if r.FormValue("host_id") != "42" {
				t.Error("wrong host")
			}
			fmt.Fprint(w, `{"code":1,"data":{"id":42,"host_name":"vm42","panel_password":"a+&/"}}`)
		case "/index.php/api/cloud/panel":
			if r.FormValue("host_name") != "vm42" || r.FormValue("panel_password") != "a+&/" {
				t.Error("wrong instance credentials")
			}
			w.Header().Set("Location", "/panel/login?ticket=demo%2B42")
			w.WriteHeader(302)
		default:
			t.Error("must not follow user link on the server")
		}
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "fixture", time.Second*3)
	h, err := c.GetHostInfo(t.Context(), 42)
	if err != nil {
		t.Fatal(err)
	}
	address, err := c.GetPanelURL(t.Context(), h.HostName, h.PanelPassword)
	if err != nil || address != srv.URL+"/panel/login?ticket=demo%2B42" {
		t.Fatal("panel target mismatch", err)
	}
}
