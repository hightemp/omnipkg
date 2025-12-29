package api

import (
	"io/fs"
	"net/http"
	"strings"

	"omnipkg/backend/internal/static"
)

func (s *Server) registerStaticRoutes() {
	if !static.HasIndex() {
		return
	}
	dist, err := static.DistFS()
	if err != nil {
		return
	}
	fileServer := http.FileServer(http.FS(dist))
	s.r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(dist, path); err != nil {
			r.URL.Path = "/index.html"
			fileServer.ServeHTTP(w, r)
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}
