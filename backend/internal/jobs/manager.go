package jobs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

type State string

const (
	StateQueued   State = "queued"
	StateRunning  State = "running"
	StateSuccess  State = "success"
	StateFailed   State = "failed"
	StateCanceled State = "canceled"
)

type Stream string

const (
	StreamStdout Stream = "stdout"
	StreamStderr Stream = "stderr"
)

type LogLine struct {
	Ts     time.Time `json:"ts"`
	Stream Stream    `json:"stream"`
	Line   string    `json:"line"`
}

type JobError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

type Job struct {
	mu sync.RWMutex

	ID     string `json:"id"`
	Action string `json:"action"`
	Source string `json:"source"`
	Ref    string `json:"ref"`

	State    State `json:"state"`
	Progress int   `json:"progress"`

	CreatedAt  time.Time  `json:"createdAt"`
	StartedAt  *time.Time `json:"startedAt"`
	FinishedAt *time.Time `json:"finishedAt"`

	Error   *JobError `json:"error"`
	LogTail []LogLine `json:"logTail"`

	logCap int
	cancel context.CancelFunc
	broker *Broker
}

func (j *Job) Snapshot() Job {
	j.mu.RLock()
	defer j.mu.RUnlock()
	cp := *j
	cp.mu = sync.RWMutex{}
	cp.cancel = nil
	cp.broker = nil
	// slice copy
	if j.LogTail != nil {
		cp.LogTail = append([]LogLine(nil), j.LogTail...)
	}
	return cp
}

func (j *Job) SetProgress(p int) {
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	j.mu.Lock()
	j.Progress = p
	snap := j.broker
	j.mu.Unlock()
	if snap != nil {
		snap.Broadcast("job.updated", map[string]any{"job": j.Snapshot()})
	}
}

func (j *Job) SetError(code, msg string, details map[string]any) {
	j.mu.Lock()
	j.Error = &JobError{Code: code, Message: msg, Details: details}
	snap := j.broker
	j.mu.Unlock()
	if snap != nil {
		snap.Broadcast("job.updated", map[string]any{"job": j.Snapshot()})
	}
}

func (j *Job) AppendLog(stream Stream, line string) {
	if line == "" {
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.logCap <= 0 {
		j.logCap = 200
	}
	ts := time.Now().UTC()
	j.LogTail = append(j.LogTail, LogLine{Ts: ts, Stream: stream, Line: line})
	if len(j.LogTail) > j.logCap {
		// drop oldest
		drop := len(j.LogTail) - j.logCap
		j.LogTail = append([]LogLine(nil), j.LogTail[drop:]...)
	}

	if j.broker != nil {
		j.broker.Broadcast("job.log", map[string]any{
			"jobId":  j.ID,
			"ts":     ts.Format(time.RFC3339Nano),
			"stream": stream,
			"line":   line,
		})
	}
}

type Spec struct {
	Action  string
	Source  string
	Ref     string
	Options map[string]any
	Run     func(ctx context.Context, job *Job) error
}

type Manager struct {
	mu sync.RWMutex

	jobs       map[string]*Job
	order      []string
	maxHistory int

	broker *Broker
}

func NewManager(broker *Broker, maxHistory int) *Manager {
	if maxHistory <= 0 {
		maxHistory = 100
	}
	return &Manager{
		jobs:       map[string]*Job{},
		maxHistory: maxHistory,
		broker:     broker,
	}
}

func (m *Manager) Enqueue(spec Spec) (*Job, error) {
	if spec.Action == "" || spec.Source == "" || spec.Ref == "" {
		return nil, errors.New("invalid job spec")
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	ctx, cancel := context.WithCancel(context.Background())

	j := &Job{
		ID:         id,
		Action:     spec.Action,
		Source:     spec.Source,
		Ref:        spec.Ref,
		State:      StateQueued,
		Progress:   0,
		CreatedAt:  now,
		StartedAt:  nil,
		FinishedAt: nil,
		Error:      nil,
		LogTail:    []LogLine{},
		logCap:     250,
		cancel:     cancel,
		broker:     m.broker,
	}

	m.mu.Lock()
	m.jobs[id] = j
	m.order = append(m.order, id)
	if len(m.order) > m.maxHistory {
		evict := m.order[0]
		m.order = m.order[1:]
		delete(m.jobs, evict)
	}
	m.mu.Unlock()

	if m.broker != nil {
		m.broker.Broadcast("job.created", map[string]any{"job": j.Snapshot()})
	}

	go m.run(ctx, j, spec)
	return j, nil
}

func (m *Manager) run(ctx context.Context, j *Job, spec Spec) {
	now := time.Now().UTC()
	j.mu.Lock()
	j.State = StateRunning
	j.StartedAt = &now
	j.Progress = 1
	j.mu.Unlock()
	if m.broker != nil {
		m.broker.Broadcast("job.updated", map[string]any{"job": j.Snapshot()})
	}

	run := spec.Run
	if run == nil {
		run = func(ctx context.Context, job *Job) error {
			job.AppendLog(StreamStderr, "not implemented")
			return errors.New("not implemented")
		}
	}

	err := run(ctx, j)
	finished := time.Now().UTC()

	if err != nil {
		if errors.Is(err, context.Canceled) {
			j.mu.Lock()
			j.State = StateCanceled
			j.FinishedAt = &finished
			j.Progress = 100
			if j.Error == nil {
				j.Error = &JobError{Code: "canceled", Message: "canceled"}
			}
			j.mu.Unlock()
		} else {
			j.mu.Lock()
			j.State = StateFailed
			j.FinishedAt = &finished
			j.Progress = 100
			if j.Error == nil {
				j.Error = &JobError{Code: "failed", Message: err.Error()}
			}
			j.mu.Unlock()
		}
	} else {
		j.mu.Lock()
		j.State = StateSuccess
		j.FinishedAt = &finished
		j.Progress = 100
		j.mu.Unlock()
	}

	if m.broker != nil {
		m.broker.Broadcast("job.finished", map[string]any{"job": j.Snapshot()})
	}
}

func (m *Manager) Get(id string) (*Job, bool) {
	m.mu.RLock()
	j, ok := m.jobs[id]
	m.mu.RUnlock()
	return j, ok
}

func (m *Manager) List(limit, offset int) ([]Job, int) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	m.mu.RLock()
	total := len(m.order)

	// newest first
	ids := make([]string, 0, total)
	for i := total - 1; i >= 0; i-- {
		ids = append(ids, m.order[i])
	}
	m.mu.RUnlock()

	if offset >= len(ids) {
		return []Job{}, total
	}

	end := offset + limit
	if end > len(ids) {
		end = len(ids)
	}

	items := make([]Job, 0, end-offset)
	for _, id := range ids[offset:end] {
		if j, ok := m.Get(id); ok {
			items = append(items, j.Snapshot())
		}
	}
	return items, total
}

func (m *Manager) Cancel(id string) bool {
	j, ok := m.Get(id)
	if !ok {
		return false
	}
	j.mu.Lock()
	c := j.cancel
	state := j.State
	j.mu.Unlock()

	if c == nil {
		return false
	}
	if state == StateSuccess || state == StateFailed || state == StateCanceled {
		return false
	}
	c()
	if m.broker != nil {
		m.broker.Broadcast("job.updated", map[string]any{"job": j.Snapshot()})
	}
	return true
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
