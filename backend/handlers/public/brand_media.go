package public

import (
	"bytes"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/web"
)

func BrandMedia(r *web.Request) *web.Response {
	filename := filepath.Base(strings.TrimSpace(r.PathValue("file")))
	if filename == "" || filename == "." || filename == ".." {
		return web.Abort(http.StatusNotFound)
	}

	data, err := os.ReadFile(filepath.Join("storage", "uploads", "brand", filename))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	ext := strings.ToLower(filepath.Ext(filename))
	ct := ""
	switch ext {
	case ".svg":
		ct = "image/svg+xml"
	case ".webp":
		ct = "image/webp"
	default:
		ct = mime.TypeByExtension(ext)
	}
	if ct == "" {
		ct = http.DetectContentType(data)
	}

	return web.Stream(func(w io.Writer) error {
		_, writeErr := bytes.NewReader(data).WriteTo(w)
		return writeErr
	}).
		WithHeader("Content-Type", ct).
		WithHeader("Cache-Control", "public, max-age=86400")
}
