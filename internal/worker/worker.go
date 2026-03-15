package worker

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/blakefullerton/dcompute/internal/config"
	"github.com/blakefullerton/dcompute/internal/models"
	"github.com/blakefullerton/dcompute/internal/queue"
	"github.com/blakefullerton/dcompute/internal/store"
)

type Worker struct {
	store    *store.Store
	queue    *queue.Queue
	execCfg  ExecutorConfig
	fallback bool
	timeout  time.Duration
}

func New(s *store.Store, q *queue.Queue, cfg config.Config) *Worker {
	_, kernelErr := os.Stat(cfg.KernelImagePath)
	_, rootfsErr := os.Stat(cfg.RootfsImagePath)
	useFallback := kernelErr != nil || rootfsErr != nil

	if useFallback {
		log.Println("WARNING: firecracker kernel/rootfs not found, using host fallback executor")
	}

	return &Worker{
		store: s,
		queue: q,
		execCfg: ExecutorConfig{
			KernelImagePath: cfg.KernelImagePath,
			RootfsImagePath: cfg.RootfsImagePath,
			Timeout:         cfg.JobTimeout,
		},
		fallback: useFallback,
		timeout:  cfg.JobTimeout,
	}
}

// Run starts the worker loop. It blocks until the context is cancelled.
func (w *Worker) Run(ctx context.Context) error {
	log.Println("worker started, waiting for jobs...")

	for {
		select {
		case <-ctx.Done():
			log.Println("worker shutting down")
			return ctx.Err()
		default:
		}

		jobID, err := w.queue.Dequeue(ctx, 5*time.Second)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			log.Printf("dequeue error: %v", err)
			time.Sleep(time.Second)
			continue
		}

		if jobID == "" {
			continue
		}

		if err := w.processJob(ctx, jobID); err != nil {
			log.Printf("job %s failed: %v", jobID, err)
		}
	}
}

func (w *Worker) processJob(ctx context.Context, jobID string) error {
	job, err := w.store.GetJob(ctx, jobID)
	if err != nil {
		return fmt.Errorf("fetch job: %w", err)
	}

	log.Printf("processing job %s (image=%s command=%q)", job.ID, job.Image, job.Command)

	if err := w.store.UpdateJobStatus(ctx, job.ID, models.StatusRunning); err != nil {
		return fmt.Errorf("update status to running: %w", err)
	}

	var result ExecResult
	if w.fallback {
		result = ExecuteFallback(ctx, w.timeout, job.Command, job.Code)
	} else {
		result = Execute(ctx, w.execCfg, job.Image, job.Command, job.Code)
	}

	combinedLogs := result.Stdout
	if result.Stderr != "" {
		combinedLogs += "\n--- stderr ---\n" + result.Stderr
	}

	if result.Err != nil {
		log.Printf("job %s failed: %v", job.ID, result.Err)
		return w.store.SetJobResult(ctx, job.ID, models.StatusFailed, result.Stdout, combinedLogs)
	}

	log.Printf("job %s completed", job.ID)
	return w.store.SetJobResult(ctx, job.ID, models.StatusCompleted, result.Stdout, combinedLogs)
}
