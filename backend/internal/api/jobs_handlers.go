package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"omnipkg/backend/internal/jobs"
)

type actionRequest struct {
	Source  string         `json:"source"`
	Ref     string         `json:"ref"`
	Options map[string]any `json:"options"`
}

func (s *Server) registerJobsRoutes() {
	s.r.Get("/api/v1/events", s.handleEvents())
	s.r.Get("/api/v1/jobs/{jobId}", s.handleJobGet())
	s.r.Get("/api/v1/jobs", s.handleJobsList())
	s.r.Post("/api/v1/jobs/{jobId}/cancel", s.handleJobCancel())

	s.r.Post("/api/v1/actions/install", s.handleAction("install"))
	s.r.Post("/api/v1/actions/remove", s.handleAction("remove"))
	s.r.Post("/api/v1/actions/update", s.handleAction("update"))
}

func (s *Server) handleEvents() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.broker == nil {
			writeError(w, http.StatusServiceUnavailable, "events_unavailable", "events not available", nil)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")

		fl, ok := w.(http.Flusher)
		if !ok {
			writeError(w, http.StatusInternalServerError, "flusher_unavailable", "streaming unsupported", nil)
			return
		}

		ctx := r.Context()
		ch := s.broker.Subscribe(ctx, 128)
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()

		// initial comment to open stream
		_, _ = w.Write([]byte(": ok\n\n"))
		fl.Flush()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _ = w.Write([]byte(": ping\n\n"))
				fl.Flush()
			case msg, ok := <-ch:
				if !ok {
					return
				}
				_, _ = w.Write(msg)
				fl.Flush()
			}
		}
	}
}

func (s *Server) handleJobsList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

		items, total := s.jobs.List(limit, offset)
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "totalApprox": total})
	}
}

func (s *Server) handleJobGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "jobId")
		j, ok := s.jobs.Get(id)
		if !ok {
			writeError(w, http.StatusNotFound, "job_not_found", "job not found", map[string]any{"jobId": id})
			return
		}
		writeJSON(w, http.StatusOK, j.Snapshot())
	}
}

func (s *Server) handleJobCancel() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "jobId")
		ok := s.jobs.Cancel(id)
		if !ok {
			writeError(w, http.StatusNotFound, "job_not_cancelable", "job not cancelable", map[string]any{"jobId": id})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

func (s *Server) handleAction(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req actionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "bad_json", "invalid json", map[string]any{"cause": err.Error()})
			return
		}
		if req.Source == "" || req.Ref == "" {
			writeError(w, http.StatusBadRequest, "invalid_request", "source and ref are required", nil)
			return
		}

		j, err := s.jobs.Enqueue(jobs.Spec{
			Action:  action,
			Source:  req.Source,
			Ref:     req.Ref,
			Options: req.Options,
			Run: func(ctx context.Context, job *jobs.Job) error {
				if s.actions == nil {
					job.SetError("not_configured", "actions executor not configured", nil)
					return errors.New("actions not configured")
				}
				return s.actions.Run(ctx, job, action, req.Source, req.Ref, req.Options)
			},
		})
		if err != nil {
			writeError(w, http.StatusBadRequest, "enqueue_failed", "failed to create job", map[string]any{"cause": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"jobId": j.ID})
	}
}
