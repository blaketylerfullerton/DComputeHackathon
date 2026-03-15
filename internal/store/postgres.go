package store

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/blakefullerton/dcompute/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migration.sql
var migrationSQL string

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	s := &Store{pool: pool}
	if err := s.migrate(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}
	if err := s.migrateSandboxes(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("run sandbox migrations: %w", err)
	}

	return s, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) migrate(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, migrationSQL)
	return err
}

func (s *Store) CreateJob(ctx context.Context, job *models.Job) error {
	const q = `
		INSERT INTO jobs (id, status, image, command, code, hostname, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	now := time.Now().UTC()
	job.CreatedAt = now
	job.UpdatedAt = now
	job.Status = models.StatusPending

	_, err := s.pool.Exec(ctx, q,
		job.ID, job.Status, job.Image, job.Command, job.Code, job.Hostname,
		job.CreatedAt, job.UpdatedAt,
	)
	return err
}

func (s *Store) GetJob(ctx context.Context, id string) (*models.Job, error) {
	const q = `
		SELECT id, status, image, command, code, result, logs, hostname, created_at, updated_at
		FROM jobs WHERE id = $1`

	job := &models.Job{}
	err := s.pool.QueryRow(ctx, q, id).Scan(
		&job.ID, &job.Status, &job.Image, &job.Command, &job.Code,
		&job.Result, &job.Logs, &job.Hostname, &job.CreatedAt, &job.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return job, nil
}

func (s *Store) UpdateJobStatus(ctx context.Context, id, status string) error {
	const q = `UPDATE jobs SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := s.pool.Exec(ctx, q, status, time.Now().UTC(), id)
	return err
}

func (s *Store) SetJobResult(ctx context.Context, id, status, result, logs string) error {
	const q = `UPDATE jobs SET status = $1, result = $2, logs = $3, updated_at = $4 WHERE id = $5`
	_, err := s.pool.Exec(ctx, q, status, result, logs, time.Now().UTC(), id)
	return err
}
