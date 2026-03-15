package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/blakefullerton/dcompute/internal/models"
	"github.com/blakefullerton/dcompute/internal/store"
	"github.com/google/uuid"
)

const (
	defaultTimeoutMs = 5 * 60 * 1000 // 5 minutes
	maxTimeoutMs     = 24 * 60 * 60 * 1000 // 24 hours
	cleanupInterval  = 30 * time.Second
)

type Manager struct {
	store   *store.Store
	baseDir string
	mu      sync.RWMutex
}

func NewManager(s *store.Store, baseDir string) (*Manager, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("create sandbox base dir: %w", err)
	}
	return &Manager{store: s, baseDir: baseDir}, nil
}

func (m *Manager) Create(ctx context.Context, req models.CreateSandboxRequest) (*models.Sandbox, error) {
	id := uuid.New().String()
	workDir := filepath.Join(m.baseDir, id)

	if err := os.MkdirAll(workDir, 0755); err != nil {
		return nil, fmt.Errorf("create sandbox dir: %w", err)
	}

	timeoutMs := req.TimeoutMs
	if timeoutMs <= 0 {
		timeoutMs = defaultTimeoutMs
	}
	if timeoutMs > maxTimeoutMs {
		timeoutMs = maxTimeoutMs
	}

	sb := &models.Sandbox{
		ID:        id,
		Status:    models.SandboxStatusCreating,
		Image:     req.Image,
		WorkDir:   workDir,
		TimeoutMs: timeoutMs,
		ExpiresAt: time.Now().UTC().Add(time.Duration(timeoutMs) * time.Millisecond),
	}

	if req.Source != nil && req.Source.Git != nil {
		sb.SourceURL = req.Source.Git.URL
	}

	if err := m.store.CreateSandbox(ctx, sb); err != nil {
		os.RemoveAll(workDir)
		return nil, fmt.Errorf("persist sandbox: %w", err)
	}

	if sb.SourceURL != "" {
		if err := m.cloneRepo(ctx, sb.SourceURL, workDir); err != nil {
			m.store.UpdateSandboxStatus(ctx, id, models.SandboxStatusError)
			return nil, fmt.Errorf("clone repository: %w", err)
		}
	}

	sb.Status = models.SandboxStatusRunning
	if err := m.store.UpdateSandboxStatus(ctx, id, models.SandboxStatusRunning); err != nil {
		return nil, fmt.Errorf("update status: %w", err)
	}

	log.Printf("sandbox %s created (work_dir=%s, expires=%s)", id, workDir, sb.ExpiresAt.Format(time.RFC3339))
	return sb, nil
}

func (m *Manager) Get(ctx context.Context, id string) (*models.Sandbox, error) {
	return m.store.GetSandbox(ctx, id)
}

func (m *Manager) Exec(ctx context.Context, id, command string) (*models.SandboxExecResponse, error) {
	sb, err := m.store.GetSandbox(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get sandbox: %w", err)
	}

	if sb.Status != models.SandboxStatusRunning {
		return nil, fmt.Errorf("sandbox is not running (status=%s)", sb.Status)
	}

	if time.Now().UTC().After(sb.ExpiresAt) {
		m.store.UpdateSandboxStatus(ctx, id, models.SandboxStatusStopped)
		return nil, fmt.Errorf("sandbox has expired")
	}

	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = sb.WorkDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	exitCode := 0
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			return nil, fmt.Errorf("exec command: %w", err)
		}
	}

	return &models.SandboxExecResponse{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: exitCode,
	}, nil
}

func (m *Manager) Extend(ctx context.Context, id string, additionalMs int64) (time.Time, error) {
	sb, err := m.store.GetSandbox(ctx, id)
	if err != nil {
		return time.Time{}, fmt.Errorf("get sandbox: %w", err)
	}

	if sb.Status != models.SandboxStatusRunning {
		return time.Time{}, fmt.Errorf("sandbox is not running (status=%s)", sb.Status)
	}

	newExpiry := sb.ExpiresAt.Add(time.Duration(additionalMs) * time.Millisecond)

	maxExpiry := sb.CreatedAt.Add(time.Duration(maxTimeoutMs) * time.Millisecond)
	if newExpiry.After(maxExpiry) {
		newExpiry = maxExpiry
	}

	if err := m.store.ExtendSandbox(ctx, id, newExpiry); err != nil {
		return time.Time{}, fmt.Errorf("extend sandbox: %w", err)
	}

	log.Printf("sandbox %s extended to %s", id, newExpiry.Format(time.RFC3339))
	return newExpiry, nil
}

func (m *Manager) Destroy(ctx context.Context, id string) error {
	sb, err := m.store.GetSandbox(ctx, id)
	if err != nil {
		return fmt.Errorf("get sandbox: %w", err)
	}

	if sb.WorkDir != "" {
		os.RemoveAll(sb.WorkDir)
	}

	if err := m.store.DeleteSandbox(ctx, id); err != nil {
		return fmt.Errorf("delete sandbox: %w", err)
	}

	log.Printf("sandbox %s destroyed", id)
	return nil
}

// CleanupLoop runs in the background and destroys expired sandboxes.
func (m *Manager) CleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.cleanupExpired(ctx)
		}
	}
}

func (m *Manager) cleanupExpired(ctx context.Context) {
	expired, err := m.store.ListExpiredSandboxes(ctx)
	if err != nil {
		log.Printf("cleanup: failed to list expired sandboxes: %v", err)
		return
	}

	for _, sb := range expired {
		if err := m.Destroy(ctx, sb.ID); err != nil {
			log.Printf("cleanup: failed to destroy sandbox %s: %v", sb.ID, err)
		}
	}
}

func (m *Manager) cloneRepo(ctx context.Context, url, dir string) error {
	cmd := exec.CommandContext(ctx, "git", "clone", url, ".")
	cmd.Dir = dir

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git clone: %s", stderr.String())
	}
	return nil
}
