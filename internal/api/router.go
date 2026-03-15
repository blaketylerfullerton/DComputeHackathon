package api

import (
	"github.com/blakefullerton/dcompute/internal/queue"
	"github.com/blakefullerton/dcompute/internal/sandbox"
	"github.com/blakefullerton/dcompute/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(s *store.Store, q *queue.Queue, sbm *sandbox.Manager) *chi.Mux {
	h := &handler{store: s, queue: q}
	sh := &sandboxHandler{manager: sbm}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	r.Post("/jobs", h.SubmitJob)
	r.Get("/jobs/{id}", h.GetJob)
	r.Get("/jobs/{id}/logs", h.GetJobLogs)

	r.Post("/sandboxes", sh.CreateSandbox)
	r.Get("/sandboxes/{id}", sh.GetSandbox)
	r.Post("/sandboxes/{id}/exec", sh.ExecInSandbox)
	r.Post("/sandboxes/{id}/extend", sh.ExtendSandbox)
	r.Delete("/sandboxes/{id}", sh.DestroySandbox)

	return r
}
