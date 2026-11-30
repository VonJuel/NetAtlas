package api

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"netatlas/internal/scanner"
	"netatlas/internal/storage"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

var ErrBusy = errors.New("a scan is already running")
var ErrInvalidScan = errors.New("invalid scan request")

type ScanRequest struct {
	Target      string   `json:"target"`
	Targets     []string `json:"targets"`
	Exclusions  []string `json:"exclusions"`
	Concurrency int      `json:"concurrency"`
	TimeoutMS   int      `json:"timeout_ms"`
	Ports       []int    `json:"ports"`
}

type ScanManager struct {
	store   *storage.Store
	allowed []string
	mu      sync.Mutex
	active  map[string]context.CancelFunc
}

func NewScanManager(store *storage.Store, allowed []string) (*ScanManager, error) {
	if len(allowed) == 0 {
		allowed = scanner.DefaultAllowed()
	}
	if _, err := scanner.ParseTargets([]string{"127.0.0.1"}, nil, append(allowed, "127.0.0.1")); err != nil {
		return nil, err
	}
	return &ScanManager{store: store, allowed: allowed, active: make(map[string]context.CancelFunc)}, nil
}

func (m *ScanManager) Start(request ScanRequest) (storage.Job, error) {
	targets := request.Targets
	if request.Target != "" {
		targets = append(targets, request.Target)
	}
	addresses, err := scanner.ParseTargets(targets, request.Exclusions, m.allowed)
	if err != nil {
		return storage.Job{}, fmt.Errorf("%w: %v", ErrInvalidScan, err)
	}
	if request.Concurrency == 0 {
		request.Concurrency = 32
	}
	if request.Concurrency < 1 || request.Concurrency > 64 {
		return storage.Job{}, fmt.Errorf("%w: concurrency must be between 1 and 64", ErrInvalidScan)
	}
	if request.TimeoutMS == 0 {
		request.TimeoutMS = 800
	}
	if request.TimeoutMS < 100 || request.TimeoutMS > 5000 {
		return storage.Job{}, fmt.Errorf("%w: timeout_ms must be between 100 and 5000", ErrInvalidScan)
	}
	if len(request.Ports) == 0 {
		request.Ports = []int{80, 443, 22, 445, 3389}
	}
	if len(request.Ports) > 16 {
		return storage.Job{}, fmt.Errorf("%w: at most 16 TCP ports are allowed", ErrInvalidScan)
	}
	for _, port := range request.Ports {
		if port < 1 || port > 65535 {
			return storage.Job{}, fmt.Errorf("%w: invalid TCP port %d", ErrInvalidScan, port)
		}
	}
	job := storage.Job{ID: uuid.NewString(), Target: strings.Join(targets, ", "), Status: "queued", Total: len(addresses), CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.active) != 0 {
		return storage.Job{}, ErrBusy
	}
	if err := m.store.AddJob(context.Background(), job); err != nil {
		return storage.Job{}, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.active[job.ID] = cancel
	go m.run(ctx, cancel, job, addresses, scanner.Options{Concurrency: request.Concurrency, Timeout: time.Duration(request.TimeoutMS) * time.Millisecond, Ports: request.Ports})
	return job, nil
}

func (m *ScanManager) Cancel(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	cancel, ok := m.active[id]
	if ok {
		cancel()
	}
	return ok
}

func (m *ScanManager) run(ctx context.Context, cancel context.CancelFunc, job storage.Job, addresses []netip.Addr, options scanner.Options) {
	defer cancel()
	job.Status = "running"
	if err := m.store.UpdateJob(context.Background(), job); err != nil {
		job.Error = err.Error()
	}
	err := scanner.Run(ctx, addresses, options, func(result scanner.Result, found bool) error {
		job.Checked++
		if found {
			if err := m.store.SaveResult(ctx, result); err != nil {
				return err
			}
			job.Found++
		}
		return m.store.UpdateJob(ctx, job)
	})
	job.FinishedAt = time.Now().UTC().Format(time.RFC3339Nano)
	switch {
	case errors.Is(err, context.Canceled):
		job.Status = "cancelled"
	case err != nil:
		job.Status = "failed"
		job.Error = err.Error()
	default:
		job.Status = "completed"
	}
	m.mu.Lock()
	_ = m.store.UpdateJob(context.Background(), job)
	delete(m.active, job.ID)
	m.mu.Unlock()
}
