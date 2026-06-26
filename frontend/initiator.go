package frontend

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
)

//go:embed web
var webFS embed.FS

func RegisterRoutes(serveMux *http.ServeMux) error {
	spaFS, err := fs.Sub(webFS, "web")
	if err != nil {
		return fmt.Errorf("extracting web fs: %w", err)
	}
	serveMux.HandleFunc("/", spaHandler(spaFS))
	return nil
}

// spaHandler serves the SPA with client-side routing fallback.
// Any request that does not match an existing file falls back to index.html.
func spaHandler(spaFS fs.FS) http.HandlerFunc {
	fileServer := http.FileServer(http.FS(spaFS))
	index, err := spaFS.Open("index.html")
	if err != nil {
		panic(fmt.Sprintf("web/index.html not found: %v", err))
	}
	index.Close()

	return func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean(r.URL.Path)
		if p == "/" {
			f, _ := spaFS.Open("index.html")
			if f != nil {
				defer f.Close()
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				io.Copy(w, f)
			}
			return
		}
		f, err := spaFS.Open(p[1:])
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			f404, _ := spaFS.Open("404.html")
			if f404 != nil {
				defer f404.Close()
				io.Copy(w, f404)
			} else {
				io.WriteString(w, "404 Not Found")
			}
			return
		}
		f.Close()
		fileServer.ServeHTTP(w, r)
	}
}
