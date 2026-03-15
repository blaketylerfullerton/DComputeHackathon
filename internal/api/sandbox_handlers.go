package api

import (
	"encoding/json"
	"net/http"

	"github.com/blakefullerton/dcompute/internal/models"
	"github.com/blakefullerton/dcompute/internal/sandbox"
	"github.com/go-chi/chi/v5"
)

type sandboxHandler struct {
	manager *sandbox.Manager
}

func (h *sandboxHandler) CreateSandbox(w http.ResponseWriter, r *http.Request) {
	var req models.CreateSandboxRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sb, err := h.manager.Create(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.CreateSandboxResponse{
		ID:        sb.ID,
		Status:    sb.Status,
		ExpiresAt: sb.ExpiresAt,
	})
}

func (h *sandboxHandler) GetSandbox(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	sb, err := h.manager.Get(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "sandbox not found")
		return
	}

	json.NewEncoder(w).Encode(models.SandboxStatusResponse{
		ID:        sb.ID,
		Status:    sb.Status,
		ExpiresAt: sb.ExpiresAt,
		CreatedAt: sb.CreatedAt,
	})
}

func (h *sandboxHandler) ExecInSandbox(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req models.SandboxExecRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Command == "" {
		writeError(w, http.StatusBadRequest, "command is required")
		return
	}

	result, err := h.manager.Exec(r.Context(), id, req.Command)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	json.NewEncoder(w).Encode(result)
}

func (h *sandboxHandler) ExtendSandbox(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req models.ExtendSandboxRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.TimeoutMs <= 0 {
		writeError(w, http.StatusBadRequest, "timeout_ms must be positive")
		return
	}

	newExpiry, err := h.manager.Extend(r.Context(), id, req.TimeoutMs)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	json.NewEncoder(w).Encode(models.ExtendSandboxResponse{ExpiresAt: newExpiry})
}

func (h *sandboxHandler) DestroySandbox(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.manager.Destroy(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
