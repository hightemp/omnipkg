package sources

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"

	"omnipkg/backend/internal/snapd"
)

type DetectOptions struct {
	Timeout time.Duration
}

type SourceStatus struct {
	Source    string         `json:"source"`
	Available bool           `json:"available"`
	Version   string         `json:"version,omitempty"`
	Details   map[string]any `json:"details,omitempty"`
}

func DetectAll(ctx context.Context, opts DetectOptions) ([]SourceStatus, error) {
	if opts.Timeout <= 0 {
		opts.Timeout = 1500 * time.Millisecond
	}
	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	apt := detectAPT()
	flatpak := detectFlatpak(ctx)
	snap := detectSnap(ctx)

	return []SourceStatus{apt, snap, flatpak}, nil
}

func detectAPT() SourceStatus {
	st := SourceStatus{Source: "apt", Details: map[string]any{}}
	aptCache, err1 := exec.LookPath("apt-cache")
	dpkgQuery, err2 := exec.LookPath("dpkg-query")
	aptGet, err3 := exec.LookPath("apt-get")
	st.Details["apt-cache"] = aptCache
	st.Details["dpkg-query"] = dpkgQuery
	st.Details["apt-get"] = aptGet
	st.Available = err1 == nil && err2 == nil && err3 == nil
	if !st.Available {
		st.Details["error"] = "missing required binaries"
	}
	return st
}

func detectFlatpak(ctx context.Context) SourceStatus {
	st := SourceStatus{Source: "flatpak", Details: map[string]any{}}
	bin, err := exec.LookPath("flatpak")
	st.Details["flatpak"] = bin
	st.Available = err == nil
	if !st.Available {
		st.Details["error"] = "flatpak binary not found"
		return st
	}

	if ctx == nil {
		ctx = context.Background()
	}
	out, err := exec.CommandContext(ctx, bin, "remotes", "--columns=name").CombinedOutput()
	if err != nil {
		st.Available = false
		st.Details["error"] = "flatpak remotes failed"
		if msg := strings.TrimSpace(string(out)); msg != "" {
			st.Details["cause"] = msg
		}
		return st
	}

	remotes := parseFlatpakRemotes(out)
	st.Details["remotes"] = remotes
	st.Details["remotesCount"] = len(remotes)
	if len(remotes) == 0 {
		st.Available = false
		st.Details["error"] = "no flatpak remotes configured"
	}
	return st
}

func parseFlatpakRemotes(out []byte) []string {
	lines := strings.Split(string(out), "\n")
	remotes := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if line == "" {
			continue
		}
		if idx := strings.IndexByte(line, '\t'); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line != "" {
			remotes = append(remotes, line)
		}
	}
	return remotes
}

func detectSnap(ctx context.Context) SourceStatus {
	st := SourceStatus{Source: "snap", Details: map[string]any{}}
	const sock = "/run/snapd.socket"
	st.Details["socket"] = sock

	if _, err := os.Stat(sock); err != nil {
		st.Available = false
		st.Details["error"] = "snapd socket not found"
		return st
	}

	c := snapd.NewClient(sock)
	info, err := c.SystemInfo(ctx)
	if err != nil {
		st.Available = false
		st.Details["error"] = err.Error()
		return st
	}

	st.Available = true
	if info.Version != "" {
		st.Version = info.Version
	}
	return st
}

var ErrUnavailable = errors.New("source unavailable")
