package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestListImages_DoesNotEmptyWhenLineImageIDsEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.php/api/cloud/mirror_image":
			_, _ = w.Write([]byte(`{"code":1,"msg":"succ","data":[{"id":101,"name":"ubuntu","type":"ubuntu"}]}`))
		default:
			t.Fatalf("unexpected request path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	cli := NewClient(srv.URL+"/index.php/api/cloud", "k", 2*time.Second)
	items, err := cli.ListImages(context.Background(), 9)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 image, got %d", len(items))
	}
	if items[0].ImageID != 101 {
		t.Fatalf("unexpected image id: %d", items[0].ImageID)
	}
}

func TestAreaNames(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.php/api/cloud/line":
			w.Write([]byte(`{"code":1,"data":[{"area_id":986,"area_name":"山西"},{"area_id":433},{"area_id":840}]}`))
		case "/index.php/api/cloud/area":
			w.Write([]byte(`{"code":1,"data":[{"id":986,"area_name":"old"},{"area_id":433,"area_name":"西安"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	a, e := NewClient(srv.URL, "k", time.Second).ListAreas(t.Context())
	if e != nil || len(a) != 3 {
		t.Fatal(a, e)
	}
	for _, x := range a {
		if x.Name != map[int64]string{986: "山西", 433: "西安", 840: "Area 840"}[x.ID] {
			t.Fatal(x)
		}
	}
}

func TestOpenQZPrices(t *testing.T) {
	for _, body := range []string{`{"code":1,"data":{"8":{"id":8,"price":"19.90"}}}`, `{"code":1,"data":[{"id":8,"price":19.90}]}`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) }))
		rows, err := NewClient(srv.URL, "k", time.Second).ListProducts(t.Context(), 1)
		srv.Close()
		if err != nil || len(rows) != 1 || rows[0].Price != 1990 {
			t.Fatal(rows, err)
		}
	}
}
