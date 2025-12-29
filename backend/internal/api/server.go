package api

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"

	"omnipkg/backend/internal/actions"
	"omnipkg/backend/internal/app"
	"omnipkg/backend/internal/jobs"
	"omnipkg/backend/internal/providers"
	"omnipkg/backend/internal/providers/apt"
	"omnipkg/backend/internal/providers/flatpak"
	"omnipkg/backend/internal/providers/snap"
	"omnipkg/backend/internal/snapd"
	"omnipkg/backend/internal/sources"
	"omnipkg/backend/internal/version"
)

type Config struct {
	Addr       string
	DevCORS    bool
	HelperPath string
	UsePkexec  bool
}

type Server struct {
	cfg Config
	r   chi.Router

	broker  *jobs.Broker
	jobs    *jobs.Manager
	app     *app.App
	actions *actions.Executor
}

func NewServer(cfg Config) (*Server, error) {
	broker := jobs.NewBroker()
	mgr := jobs.NewManager(broker, 200)

	ps := make([]providers.Provider, 0, 3)
	if aptCache, err1 := exec.LookPath("apt-cache"); err1 == nil {
		if dpkgQuery, err2 := exec.LookPath("dpkg-query"); err2 == nil {
			ps = append(ps, apt.New(aptCache, dpkgQuery))
		}
	}
	if fp, err := exec.LookPath("flatpak"); err == nil {
		ps = append(ps, flatpak.New(fp))
	}
	// Snap provider requires working snapd socket.
	if _, err := os.Stat("/run/snapd.socket"); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
		defer cancel()
		c := snapd.NewClient("/run/snapd.socket")
		if _, err := c.SystemInfo(ctx); err == nil {
			ps = append(ps, snap.New(c))
		}
	}
	core := app.New(ps)

	act := actions.NewExecutor(actions.ExecutorConfig{HelperPath: cfg.HelperPath, UsePkexec: cfg.UsePkexec})
	s := &Server{cfg: cfg, broker: broker, jobs: mgr, app: core, actions: act}
	s.r = chi.NewRouter()

	if cfg.DevCORS {
		s.r.Use(cors.Handler(cors.Options{
			AllowedOrigins:   []string{"http://localhost:5173", "http://127.0.0.1:5173"},
			AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
			AllowCredentials: true,
			MaxAge:           300,
		}))
	}

	s.routes()
	return s, nil
}

func (s *Server) Handler() http.Handler { return s.r }

func (s *Server) routes() {
	s.r.Get("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
	})

	s.r.Get("/api/v1/sources", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		st, err := sources.DetectAll(ctx, sources.DetectOptions{Timeout: 1200 * time.Millisecond})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "sources_detect_failed", "failed to detect sources", map[string]any{"cause": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"version": version.String(),
			"sources": st,
		})
	})

	s.registerJobsRoutes()
	s.registerPackageRoutes()
	s.registerRepoRoutes()
	s.registerStaticRoutes()
}
