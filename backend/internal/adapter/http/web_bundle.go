package http

import (
	"io"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Development builds continue to use static and static-admin.
var webRoot fs.FS

func serveBundle(c *gin.Context, path string) bool {
	path = strings.TrimPrefix(path, "/")
	if webRoot == nil || !fs.ValidPath(path) {
		return false
	}
	f, err := webRoot.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	content, ok := f.(io.ReadSeeker)
	if err != nil || st.IsDir() || !ok {
		return false
	}
	applySPACacheHeaders(c, path, path == "index.html")
	// FileServer redirects index.html to ./, which loops on SPA deep links.
	http.ServeContent(c.Writer, c.Request, path, st.ModTime(), content)
	c.Abort()
	return true
}
