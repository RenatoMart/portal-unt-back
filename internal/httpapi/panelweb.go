package httpapi

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"portal-unt-back/panel"
)

// panelWeb sirve la app React del panel (HashRouter, así que no hace falta reescritura por ruta).
func panelWeb() http.Handler {
	raiz, err := fs.Sub(panel.FS, "dist")
	if err != nil {
		return http.NotFoundHandler()
	}
	servidor := http.FileServer(http.FS(raiz))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/panel")
		if p == "" || p == "/" {
			w.Header().Set("Cache-Control", "no-cache")
			if _, err := fs.Stat(raiz, "index.html"); err != nil {
				http.Error(w, "El panel aún no está compilado: ejecuta «make panel».", http.StatusServiceUnavailable)
				return
			}
		} else if strings.HasPrefix(p, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = p
		servidor.ServeHTTP(w, r2)
	})
}
