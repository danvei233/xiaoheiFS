package http

import (
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
)

func TestEmbeddedDeepLink(t *testing.T) {
	previous := webRoot
	defer func() { webRoot = previous }()
	webRoot = fstest.MapFS{"index.html": {Data: []byte("<html>current UI</html>")}}
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest("GET", "/custom/settings/update", nil)
	if !serveBundle(ctx, "index.html") || rec.Code != 200 || rec.Body.String() != "<html>current UI</html>" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected embedded response %d %s", rec.Code, rec.Body.String())
	}
	if serveBundle(ctx, "../index.html") {
		t.Fatal("unsafe path")
	}
}
