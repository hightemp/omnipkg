package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"omnipkg/backend/internal/providers"
)

func (s *Server) registerPackageRoutes() {
	s.r.Get("/api/v1/search", s.handleSearch())
	s.r.Get("/api/v1/package/{source}/{ref}", s.handleGetPackage())
	s.r.Get("/api/v1/installed", s.handleInstalled())
	s.r.Get("/api/v1/catalog/{source}", s.handleCatalog())
}

func (s *Server) handleSearch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if q == "" {
			writeError(w, http.StatusBadRequest, "invalid_request", "q is required", nil)
			return
		}
		sources := parseCSV(r.URL.Query().Get("sources"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

		res, err := s.app.Search(r.Context(), q, sources, providers.SearchOptions{Limit: limit, Offset: offset})
		if err != nil {
			writeError(w, http.StatusBadRequest, "search_failed", "search failed", map[string]any{"cause": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, res)
	}
}

func (s *Server) handleGetPackage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		source := chi.URLParam(r, "source")
		ref := chi.URLParam(r, "ref")
		if source == "" || ref == "" {
			writeError(w, http.StatusBadRequest, "invalid_request", "source and ref are required", nil)
			return
		}
		pkg, err := s.app.Get(r.Context(), source, ref)
		if err != nil {
			writeError(w, http.StatusNotFound, "package_not_found", "package not found", map[string]any{"cause": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, pkg)
	}
}

func (s *Server) handleInstalled() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sources := parseCSV(r.URL.Query().Get("sources"))
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

		res, err := s.app.Installed(r.Context(), sources, providers.ListOptions{Limit: limit, Offset: offset, Q: q})
		if err != nil {
			writeError(w, http.StatusBadRequest, "installed_failed", "installed failed", map[string]any{"cause": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, res)
	}
}

func (s *Server) handleCatalog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		source := chi.URLParam(r, "source")
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		prefix := strings.TrimSpace(r.URL.Query().Get("prefix"))
		remote := strings.TrimSpace(r.URL.Query().Get("remote"))
		section := strings.TrimSpace(r.URL.Query().Get("section"))

		page, err := s.app.Catalog(r.Context(), source, providers.ListOptions{Limit: limit, Offset: offset, Q: q, Prefix: prefix, Remote: remote, Section: section})
		if err != nil {
			writeError(w, http.StatusBadRequest, "catalog_failed", "catalog failed", map[string]any{"cause": err.Error(), "source": source})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": page.Items, "totalApprox": page.TotalApprox})
	}
}

func parseCSV(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
