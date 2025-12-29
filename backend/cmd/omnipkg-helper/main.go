package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const aptSourcesPath = "/etc/apt/sources.list"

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
		case "apt.sources.write":
			return source == "apt"
		case "flatpak.remote.add", "flatpak.remote.remove", "flatpak.remote.modify":
			return source == "flatpak"
		case "snap.proxy.set", "snap.proxy.clear":
			return source == "snap"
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
	case "apt.sources.write":
		content, ok := opts["content"].(string)
		if !ok {
			fatal("missing sources content")
		}
		path := aptSourcesPath
		if v, ok := opts["path"].(string); ok && v != "" {
			path = v
		}
		if !isAllowedAptSourcesPath(path) {
			fatal("invalid sources path")
		}
		writeAptSources(path, content)
		return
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
	case "flatpak.remote.add":
		name := stringOpt(opts, "name")
		url := stringOpt(opts, "url")
		if name == "" || url == "" {
			fatal("flatpak remote-add requires name and url")
		}
		args = []string{"remote-add", "--if-not-exists"}
		if boolOpt(opts, "system") {
			args = append(args, "--system")
		}
		args = append(args, name, url)
	case "flatpak.remote.modify":
		name := stringOpt(opts, "name")
		url := stringOpt(opts, "url")
		if name == "" || url == "" {
			fatal("flatpak remote-modify requires name and url")
		}
		args = []string{"remote-modify"}
		if boolOpt(opts, "system") {
			args = append(args, "--system")
		}
		args = append(args, "--url="+url, name)
	case "flatpak.remote.remove":
		name := stringOpt(opts, "name")
		if name == "" {
			fatal("flatpak remote-delete requires name")
		}
		args = []string{"remote-delete"}
		if boolOpt(opts, "system") {
			args = append(args, "--system")
		}
		args = append(args, name)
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
	case "snap.proxy.set":
		store := stringOpt(opts, "proxyStore")
		if store == "" {
			fatal("snap proxy store is required")
		}
		args = []string{"set", "system", "proxy.store=" + store}
	case "snap.proxy.clear":
		args = []string{"unset", "system", "proxy.store"}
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

func writeAptSources(path, content string) {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "sources.list.*")
	if err != nil {
		fatalErr(err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		fatalErr(err)
	}
	if err := tmp.Chmod(0644); err != nil {
		_ = tmp.Close()
		fatalErr(err)
	}
	if err := tmp.Close(); err != nil {
		fatalErr(err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		fatalErr(err)
	}
}

func isAllowedAptSourcesPath(path string) bool {
	if path == aptSourcesPath {
		return true
	}
	return path == "/etc/apt/sources.list.d/ubuntu.sources"
}
