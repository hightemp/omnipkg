package actions

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"strings"
	"sync"

	"omnipkg/backend/internal/jobs"
)

type ExecutorConfig struct {
	HelperPath string
	UsePkexec  bool
}

// Executor запускает привилегированные операции через allowlisted helper.
// В MVP по умолчанию используется pkexec.
type Executor struct {
	cfg ExecutorConfig
}

func NewExecutor(cfg ExecutorConfig) *Executor {
	if cfg.HelperPath == "" {
		cfg.HelperPath = "omnipkg-helper"
	}
	// default true
	if cfg.UsePkexec {
		cfg.UsePkexec = true
	}
	return &Executor{cfg: cfg}
}

func (e *Executor) Run(ctx context.Context, job *jobs.Job, action, source, ref string, options map[string]any) error {
	if job == nil {
		return errors.New("nil job")
	}
	if strings.TrimSpace(action) == "" || strings.TrimSpace(source) == "" || strings.TrimSpace(ref) == "" {
		job.SetError("invalid_request", "action/source/ref are required", nil)
		return errors.New("invalid request")
	}

	job.SetProgress(5)

	optsJSON, _ := json.Marshal(options)
	args := []string{
		"--action", action,
		"--source", source,
		"--ref", ref,
		"--options-json", string(optsJSON),
	}

	var cmd *exec.Cmd
	if e.cfg.UsePkexec {
		cmd = exec.CommandContext(ctx, "pkexec", append([]string{e.cfg.HelperPath}, args...)...)
	} else {
		cmd = exec.CommandContext(ctx, e.cfg.HelperPath, args...)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		job.SetError("exec_failed", "stdout pipe failed", map[string]any{"cause": err.Error()})
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		job.SetError("exec_failed", "stderr pipe failed", map[string]any{"cause": err.Error()})
		return err
	}

	if err := cmd.Start(); err != nil {
		job.SetError("exec_failed", "failed to start privileged helper", map[string]any{"cause": err.Error()})
		return err
	}

	job.SetProgress(10)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		pumpLines(stdout, func(line string) { job.AppendLog(jobs.StreamStdout, line) })
	}()
	go func() {
		defer wg.Done()
		pumpLines(stderr, func(line string) { job.AppendLog(jobs.StreamStderr, line) })
	}()

	err = cmd.Wait()
	wg.Wait()

	if err != nil {
		job.SetError("action_failed", "privileged helper failed", map[string]any{"cause": err.Error()})
		return err
	}
	return nil
}

func pumpLines(r io.Reader, onLine func(string)) {
	s := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	s.Buffer(buf, 1024*1024)
	for s.Scan() {
		line := strings.TrimRight(s.Text(), "\r")
		if line == "" {
			continue
		}
		onLine(line)
	}
	if err := s.Err(); err != nil {
		br := bufio.NewReader(r)
		for {
			b, e := br.ReadBytes('\n')
			if len(b) > 0 {
				line := strings.TrimRight(string(bytes.TrimRight(b, "\n")), "\r")
				if line != "" {
					onLine(line)
				}
			}
			if e != nil {
				break
			}
		}
	}
}
