package httpx

import (
	"compress/gzip"
	"net/http"
	"strings"
	"sync"
)

var poolGzip = sync.Pool{New: func() any { return gzip.NewWriter(nil) }}

type gzipWriter struct {
	http.ResponseWriter
	zw       *gzip.Writer
	decidido bool
}

func (g *gzipWriter) decidir(status int) {
	if g.decidido {
		return
	}
	g.decidido = true
	h := g.Header()
	ct := h.Get("Content-Type")
	comprimible := (strings.HasPrefix(ct, "text/") || strings.Contains(ct, "json") || strings.Contains(ct, "javascript") || strings.Contains(ct, "svg")) &&
		h.Get("Content-Encoding") == "" && status != http.StatusNotModified && status != http.StatusNoContent && h.Get("Content-Range") == ""
	if comprimible {
		h.Set("Content-Encoding", "gzip")
		h.Add("Vary", "Accept-Encoding")
		h.Del("Content-Length")
		g.zw = poolGzip.Get().(*gzip.Writer)
		g.zw.Reset(g.ResponseWriter)
	}
}

func (g *gzipWriter) Unwrap() http.ResponseWriter { return g.ResponseWriter }

func (g *gzipWriter) WriteHeader(c int) { g.decidir(c); g.ResponseWriter.WriteHeader(c) }
func (g *gzipWriter) Write(b []byte) (int, error) {
	g.decidir(http.StatusOK)
	if g.zw != nil {
		return g.zw.Write(b)
	}
	return g.ResponseWriter.Write(b)
}
func (g *gzipWriter) cerrar() {
	if g.zw != nil {
		_ = g.zw.Close()
		poolGzip.Put(g.zw)
	}
}

// Gzip comprime las respuestas de texto/JSON/JS/CSS cuando el navegador lo acepta.
func Gzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || r.Header.Get("Range") != "" || r.Header.Get("Upgrade") != "" {
			next.ServeHTTP(w, r)
			return
		}
		g := &gzipWriter{ResponseWriter: w}
		defer g.cerrar()
		next.ServeHTTP(g, r)
	})
}
