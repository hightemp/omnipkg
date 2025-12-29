package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"

	"omnipkg/backend/internal/jobs"
)

const aptSourcesPath = "/etc/apt/sources.list"

type aptSourcesResponse struct {
	SourcesList string `json:"sourcesList"`
	Path        string `json:"path"`
}

type aptSourcesUpdateRequest struct {
	SourcesList string `json:"sourcesList"`
}

type flatpakRemote struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Comment string `json:"comment,omitempty"`
}

type flatpakRemoteRequest struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	System bool   `json:"system"`
}

type snapProxyResponse struct {
	ProxyStore string `json:"proxyStore"`
}

type snapProxyRequest struct {
	ProxyStore string `json:"proxyStore"`
	Clear      bool   `json:"clear"`
}

func (s *Server) registerRepoRoutes() {
	s.r.Get("/api/v1/repos/apt", s.handleAptSourcesGet())
	s.r.Put("/api/v1/repos/apt", s.handleAptSourcesPut())

	s.r.Get("/api/v1/repos/flatpak", s.handleFlatpakRemotesGet())
	s.r.Post("/api/v1/repos/flatpak", s.handleFlatpakRemoteAdd())
	s.r.Put("/api/v1/repos/flatpak/{name}", s.handleFlatpakRemoteUpdate())
	s.r.Delete("/api/v1/repos/flatpak/{name}", s.handleFlatpakRemoteDelete())

	s.r.Get("/api/v1/repos/snap", s.handleSnapProxyGet())
	s.r.Put("/api/v1/repos/snap", s.handleSnapProxyPut())
}

func (s *Server) handleAptSourcesGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := detectAptSourcesPath()
		b, err := os.ReadFile(path)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "apt_sources_read_failed", "failed to read apt sources", map[string]any{"cause": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, aptSourcesResponse{SourcesList: string(b), Path: path})
	}
}

func (s *Server) handleAptSourcesPut() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req aptSourcesUpdateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "bad_json", "invalid json", map[string]any{"cause": err.Error()})
			return
		}
		opts := map[string]any{
			"content": req.SourcesList,
			"path":    detectAptSourcesPath(),
		}
		j, err := s.enqueueRepoAction("apt.sources.write", "apt", "sources.list", opts)
		if err != nil {
			writeError(w, http.StatusBadRequest, "enqueue_failed", "failed to create job", map[string]any{"cause": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"jobId": j.ID})
	}
}

func (s *Server) handleFlatpakRemotesGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bin, err := exec.LookPath("flatpak")
		if err != nil {
			writeError(w, http.StatusBadRequest, "flatpak_missing", "flatpak binary not found", nil)
			return
		}
		out, err := exec.CommandContext(r.Context(), bin, "remotes", "--columns=name,comment,url").CombinedOutput()
		if err != nil {
			writeError(w, http.StatusBadRequest, "flatpak_remotes_failed", "flatpak remotes failed", map[string]any{"cause": strings.TrimSpace(string(out))})
			return
		}
		rows := parseColumns(out)
		remotes := make([]flatpakRemote, 0, len(rows))
		for _, row := range rows {
			name := at(row, 0)
			if name == "" {
				continue
			}
			remotes = append(remotes, flatpakRemote{
				Name:    name,
				Comment: at(row, 1),
				URL:     at(row, 2),
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": remotes})
	}
}

func (s *Server) handleFlatpakRemoteAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req flatpakRemoteRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "bad_json", "invalid json", map[string]any{"cause": err.Error()})
			return
		}
		if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.URL) == "" {
			writeError(w, http.StatusBadRequest, "invalid_request", "name and url are required", nil)
			return
		}
		opts := map[string]any{"name": req.Name, "url": req.URL, "system": req.System}
		j, err := s.enqueueRepoAction("flatpak.remote.add", "flatpak", req.Name, opts)
		if err != nil {
			writeError(w, http.StatusBadRequest, "enqueue_failed", "failed to create job", map[string]any{"cause": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"jobId": j.ID})
	}
}

func (s *Server) handleFlatpakRemoteUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := chi.URLParam(r, "name")
		var req flatpakRemoteRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "bad_json", "invalid json", map[string]any{"cause": err.Error()})
			return
		}
		if strings.TrimSpace(name) == "" || strings.TrimSpace(req.URL) == "" {
			writeError(w, http.StatusBadRequest, "invalid_request", "name and url are required", nil)
			return
		}
		opts := map[string]any{"name": name, "url": req.URL, "system": req.System}
		j, err := s.enqueueRepoAction("flatpak.remote.modify", "flatpak", name, opts)
		if err != nil {
			writeError(w, http.StatusBadRequest, "enqueue_failed", "failed to create job", map[string]any{"cause": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"jobId": j.ID})
	}
}

func (s *Server) handleFlatpakRemoteDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := chi.URLParam(r, "name")
		system := r.URL.Query().Get("system") == "1"
		if strings.TrimSpace(name) == "" {
			writeError(w, http.StatusBadRequest, "invalid_request", "name is required", nil)
			return
		}
		opts := map[string]any{"name": name, "system": system}
		j, err := s.enqueueRepoAction("flatpak.remote.remove", "flatpak", name, opts)
		if err != nil {
			writeError(w, http.StatusBadRequest, "enqueue_failed", "failed to create job", map[string]any{"cause": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"jobId": j.ID})
	}
}

func (s *Server) handleSnapProxyGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bin, err := exec.LookPath("snap")
		if err != nil {
			writeError(w, http.StatusBadRequest, "snap_missing", "snap binary not found", nil)
			return
		}
		out, err := exec.CommandContext(r.Context(), bin, "get", "system", "proxy.store").CombinedOutput()
		if err != nil {
			writeError(w, http.StatusBadRequest, "snap_get_failed", "snap get failed", map[string]any{"cause": strings.TrimSpace(string(out))})
			return
		}
		writeJSON(w, http.StatusOK, snapProxyResponse{ProxyStore: strings.TrimSpace(string(out))})
	}
}

func (s *Server) handleSnapProxyPut() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req snapProxyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "bad_json", "invalid json", map[string]any{"cause": err.Error()})
			return
		}
		action := "snap.proxy.set"
		opts := map[string]any{"proxyStore": strings.TrimSpace(req.ProxyStore)}
		if req.Clear || opts["proxyStore"] == "" {
			action = "snap.proxy.clear"
			opts = map[string]any{}
		}
		j, err := s.enqueueRepoAction(action, "snap", "proxy.store", opts)
		if err != nil {
			writeError(w, http.StatusBadRequest, "enqueue_failed", "failed to create job", map[string]any{"cause": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"jobId": j.ID})
	}
}

func (s *Server) enqueueRepoAction(action, source, ref string, opts map[string]any) (*jobs.Job, error) {
	if s.actions == nil {
		return nil, errors.New("actions not configured")
	}
	return s.jobs.Enqueue(jobs.Spec{
		Action:  action,
		Source:  source,
		Ref:     ref,
		Options: opts,
		Run: func(ctx context.Context, job *jobs.Job) error {
			if s.actions == nil {
				job.SetError("not_configured", "actions executor not configured", nil)
				return errors.New("actions not configured")
			}
			return s.actions.Run(ctx, job, action, source, ref, opts)
		},
	})
}

var multiSpace = regexp.MustCompile(`\s{2,}`)

func detectAptSourcesPath() string {
	b, err := os.ReadFile(aptSourcesPath)
	if err != nil {
		return aptSourcesPath
	}
	if strings.Contains(string(b), "/etc/apt/sources.list.d/ubuntu.sources") {
		return "/etc/apt/sources.list.d/ubuntu.sources"
	}
	return aptSourcesPath
}

func parseColumns(out []byte) [][]string {
	lines := strings.Split(string(out), "\n")
	rows := make([][]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if line == "" {
			continue
		}
		cols := splitColumns(line)
		if len(cols) == 0 {
			continue
		}
		rows = append(rows, cols)
	}
	return rows
}

func splitColumns(line string) []string {
	if strings.Contains(line, "\t") {
		parts := strings.Split(line, "\t")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			out = append(out, strings.TrimSpace(p))
		}
		for len(out) > 0 && out[len(out)-1] == "" {
			out = out[:len(out)-1]
		}
		return out
	}
	if multiSpace.MatchString(line) {
		parts := multiSpace.Split(line, -1)
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				out = append(out, p)
			}
		}
		return out
	}
	return []string{strings.TrimSpace(line)}
}

func at(cols []string, idx int) string {
	if idx < 0 || idx >= len(cols) {
		return ""
	}
	return strings.TrimSpace(cols[idx])
}
