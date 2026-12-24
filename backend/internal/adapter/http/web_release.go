//go:build xh_bundle

package http

import (
	"embed"
	"io/fs"
)

//go:embed all:bundle
var webFiles embed.FS

func init() { webRoot, _ = fs.Sub(webFiles, "bundle") }
