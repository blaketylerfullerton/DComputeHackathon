package store

import (
	"context"
	_ "embed"
	"time"

	"github.com/blakefullerton/dcompute/internal/models"
)

//go:embed sandbox_migration.sql
var sandboxMigrationSQL string

func (s *Store) migrateSandboxes(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, sandboxMigrationSQL)
	return err
}

func (s *Store) CreateSandbox(ctx context.Context, sb *models.Sandbox) error {
	const q = `
		INSERT INTO sandboxes (id, status, image, source_url, work_dir, timeout_ms, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	now := time.Now().UTC()
	sb.CreatedAt = now
	sb.UpdatedAt = now

	_, err := s.pool.Exec(ctx, q,
		sb.ID, sb.Status, sb.Image, sb.SourceURL, sb.WorkDir,
		sb.TimeoutMs, sb.ExpiresAt, sb.CreatedAt, sb.UpdatedAt,
	)
	return err
}

func (s *Store) GetSandbox(ctx context.Context, id string) (*models.Sandbox, error) {
	const q = `
		SELECT id, status, image, source_url, work_dir, timeout_ms, expires_at, created_at, updated_at
		FROM sandboxes WHERE id = $1`

	sb := &models.Sandbox{}
	err := s.pool.QueryRow(ctx, q, id).Scan(
		&sb.ID, &sb.Status, &sb.Image, &sb.SourceURL, &sb.WorkDir,
		&sb.TimeoutMs, &sb.ExpiresAt, &sb.CreatedAt, &sb.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return sb, nil
}

func (s *Store) UpdateSandboxStatus(ctx context.Context, id, status string) error {
	const q = `UPDATE sandboxes SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := s.pool.Exec(ctx, q, status, time.Now().UTC(), id)
	return err
}

func (s *Store) ExtendSandbox(ctx context.Context, id string, newExpiresAt time.Time) error {
	const q = `UPDATE sandboxes SET expires_at = $1, updated_at = $2 WHERE id = $3`
	_, err := s.pool.Exec(ctx, q, newExpiresAt, time.Now().UTC(), id)
	return err
}

func (s *Store) DeleteSandbox(ctx context.Context, id string) error {
	const q = `DELETE FROM sandboxes WHERE id = $1`
	_, err := s.pool.Exec(ctx, q, id)
	return err
}

func (s *Store) ListExpiredSandboxes(ctx context.Context) ([]*models.Sandbox, error) {
	const q = `
		SELECT id, status, image, source_url, work_dir, timeout_ms, expires_at, created_at, updated_at
		FROM sandboxes
		WHERE status = 'running' AND expires_at <= $1`

	rows, err := s.pool.Query(ctx, q, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sandboxes []*models.Sandbox
	for rows.Next() {
		sb := &models.Sandbox{}
		if err := rows.Scan(
			&sb.ID, &sb.Status, &sb.Image, &sb.SourceURL, &sb.WorkDir,
			&sb.TimeoutMs, &sb.ExpiresAt, &sb.CreatedAt, &sb.UpdatedAt,
		); err != nil {
			return nil, err
		}
		sandboxes = append(sandboxes, sb)
	}
	return sandboxes, rows.Err()
}
