package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/blakefullerton/dcompute/internal/models"
	"github.com/blakefullerton/dcompute/internal/queue"
	"github.com/blakefullerton/dcompute/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type handler struct {
	store *store.Store
	queue *queue.Queue
}

func (h *handler) SubmitJob(w http.ResponseWriter, r *http.Request) {
	var req models.SubmitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Image == "" || req.Command == "" {
		writeError(w, http.StatusBadRequest, "image and command are required")
		return
	}

	job := &models.Job{
		ID:       uuid.New().String(),
		Image:    req.Image,
		Command:  req.Command,
		Code:     req.Code,
		Hostname: req.Hostname,
	}

	ctx := r.Context()

	if err := h.store.CreateJob(ctx, job); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create job")
		return
	}

	if err := h.queue.Enqueue(ctx, job.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to enqueue job")
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.SubmitResponse{JobID: job.ID})
}

func (h *handler) GetJob(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	job, err := h.store.GetJob(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "job not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to fetch job")
		return
	}

	resp := models.StatusResponse{
		Status: job.Status,
	}
	if job.Status == models.StatusCompleted || job.Status == models.StatusFailed {
		resp.Result = job.Result
	}

	json.NewEncoder(w).Encode(resp)
}

func (h *handler) GetJobLogs(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	job, err := h.store.GetJob(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "job not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to fetch job")
		return
	}

	json.NewEncoder(w).Encode(models.LogsResponse{Logs: job.Logs})
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
