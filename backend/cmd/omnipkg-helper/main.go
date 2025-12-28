package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	var action string
	var source string
	var ref string
	var optionsJSON string

	flag.StringVar(&action, "action", "", "install|remove|update")
	flag.StringVar(&source, "source", "", "apt|flatpak|snap")
	flag.StringVar(&ref, "ref", "", "package ref")
	flag.StringVar(&optionsJSON, "options-json", "{}", "json options")
	flag.Parse()

	action = strings.TrimSpace(action)
	source = strings.TrimSpace(source)
	ref = strings.TrimSpace(ref)

	if action == "" || source == "" || ref == "" {
		fatal("invalid args: action/source/ref are required")
	}
	if !isAllowed(action, source) {
		fatal(fmt.Sprintf("action not allowed: %s/%s", source, action))
	}

	var opts map[string]any
	if err := json.Unmarshal([]byte(optionsJSON), &opts); err != nil {
		fatal("invalid options-json")
	}
	if opts == nil {
		opts = map[string]any{}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()

	switch source {
	case "apt":
		runAPT(ctx, action, ref, opts)
	case "flatpak":
		runFlatpak(ctx, action, ref, opts)
	case "snap":
		runSnapCLI(ctx, action, ref, opts)
	default:
		fatal("unknown source")
	}
}

func isAllowed(action, source string) bool {
	switch source {
	case "apt", "flatpak", "snap":
		switch action {
		case "install", "remove", "update":
			return true
		}
	}
	return false
}

func runAPT(ctx context.Context, action, pkg string, opts map[string]any) {
	aptGet := mustLookPath("apt-get")

	var args []string
	switch action {
	case "install":
		args = []string{"install", "-y", pkg}
	case "remove":
		purge := boolOpt(opts, "purge")
		if purge {
			args = []string{"purge", "-y", pkg}
		} else {
			args = []string{"remove", "-y", pkg}
		}
	case "update":
		args = []string{"install", "-y", "--only-upgrade", pkg}
	default:
		fatal("unknown apt action")
	}

	cmd := exec.CommandContext(ctx, aptGet, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fatalErr(err)
	}
}

func runFlatpak(ctx context.Context, action, appID string, opts map[string]any) {
	flatpak := mustLookPath("flatpak")

	var args []string
	switch action {
	case "install":
		remote := stringOpt(opts, "remote")
		if remote == "" {
			remote = "flathub"
		}
		args = []string{"install", "-y", remote, appID}
	case "remove":
		args = []string{"uninstall", "-y", appID}
	case "update":
		args = []string{"update", "-y", appID}
	default:
		fatal("unknown flatpak action")
	}

	cmd := exec.CommandContext(ctx, flatpak, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fatalErr(err)
	}
}

// MVP: snap actions are executed via `snap` CLI.
// Later: migrate to snapd /v2/snaps actions + change polling.
func runSnapCLI(ctx context.Context, action, name string, opts map[string]any) {
	snap := mustLookPath("snap")

	var args []string
	switch action {
	case "install":
		channel := stringOpt(opts, "channel")
		if channel == "" {
			channel = "stable"
		}
		args = []string{"install", name, "--channel", channel}
	case "remove":
		args = []string{"remove", name}
	case "update":
		args = []string{"refresh", name}
	default:
		fatal("unknown snap action")
	}

	cmd := exec.CommandContext(ctx, snap, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fatalErr(err)
	}
}

func mustLookPath(bin string) string {
	p, err := exec.LookPath(bin)
	if err != nil {
		fatal(fmt.Sprintf("binary not found: %s", bin))
	}
	return p
}

func boolOpt(m map[string]any, k string) bool {
	v, ok := m[k]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}

func stringOpt(m map[string]any, k string) string {
	v, ok := m[k]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func fatal(msg string) {
	_, _ = fmt.Fprintln(os.Stderr, msg)
	os.Exit(2)
}

func fatalErr(err error) {
	if err == nil {
		fatal("unknown error")
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		os.Exit(ee.ExitCode())
	}
	_, _ = fmt.Fprintln(os.Stderr, err.Error())
	os.Exit(1)
}
