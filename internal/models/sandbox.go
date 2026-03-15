package models

import "time"

const (
	SandboxStatusCreating = "creating"
	SandboxStatusRunning  = "running"
	SandboxStatusStopped  = "stopped"
	SandboxStatusError    = "error"
)

type Sandbox struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	Image     string    `json:"image"`
	SourceURL string    `json:"source_url,omitempty"`
	WorkDir   string    `json:"-"`
	TimeoutMs int64     `json:"timeout_ms"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GitSource struct {
	URL string `json:"url"`
}

type SandboxSource struct {
	Git *GitSource `json:"git,omitempty"`
}

type CreateSandboxRequest struct {
	Image     string         `json:"image"`
	Source    *SandboxSource `json:"source,omitempty"`
	TimeoutMs int64          `json:"timeout_ms,omitempty"`
}

type CreateSandboxResponse struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
}

type SandboxStatusResponse struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type SandboxExecRequest struct {
	Command string `json:"command"`
}

type SandboxExecResponse struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
}

type ExtendSandboxRequest struct {
	TimeoutMs int64 `json:"timeout_ms"`
}

type ExtendSandboxResponse struct {
	ExpiresAt time.Time `json:"expires_at"`
}
