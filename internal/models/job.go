package models

import "time"

const (
	StatusPending   = "pending"
	StatusRunning   = "running"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
)

type Job struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	Image     string    `json:"image"`
	Command   string    `json:"command"`
	Code      string    `json:"code,omitempty"`
	Result    string    `json:"result,omitempty"`
	Logs      string    `json:"logs,omitempty"`
	Hostname  string    `json:"hostname,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SubmitRequest struct {
	Image    string `json:"image"`
	Command  string `json:"command"`
	Code     string `json:"code"`
	Hostname string `json:"hostname"`
}

type SubmitResponse struct {
	JobID string `json:"job_id"`
}

type StatusResponse struct {
	Status string `json:"status"`
	Result string `json:"result,omitempty"`
}

type LogsResponse struct {
	Logs string `json:"logs"`
}
