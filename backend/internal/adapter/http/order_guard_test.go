package http

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSharedOrderRate(t *testing.T) {
	m := NewMiddleware("", nil, nil, nil, nil, nil)
	engine := gin.New()
	uid := int64(22)
	engine.Use(func(c *gin.Context) { c.Set("user_id", uid) })
	paths := []string{"/orders", "/orders/items", "/open/orders/instant/create"}
	for _, p := range paths {
		engine.POST(p, m.LimitOrderWrites("create"), func(c *gin.Context) { c.Status(204) })
	}
	for i := 0; i < 7; i++ {
		if i == 6 {
			uid++
		}
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest(http.MethodPost, paths[i%3], nil))
		if i == 5 {
			if w.Code != 429 || w.Header().Get("Retry-After") == "" {
				t.Fatal("missing limit", w.Code)
			}
		} else if w.Code != 204 {
			t.Fatal(i, w.Code)
		}
	}
}
