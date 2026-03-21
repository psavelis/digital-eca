// Package postgres provides the PostgreSQL AuditRepository adapter.
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	domain "github.com/psavelis/digital-eca/internal/domain/verification"
)

const insertAuditRecord = `
INSERT INTO audit_records (
	id, user_id, request_id, verified_at,
	cpf_valid, liveness_pass, liveness_score,
	dob_extracted, face_match, similarity,
	age_confirmed, passed, failure_reason
) VALUES (
	$1, $2, $3, $4,
	$5, $6, $7,
	$8, $9, $10,
	$11, $12, $13
)`

// AuditRepository persists AuditRecord entities (no PII).
type AuditRepository struct {
	pool *pgxpool.Pool
}

// NewAuditRepository constructs the repository.
func NewAuditRepository(pool *pgxpool.Pool) *AuditRepository {
	return &AuditRepository{pool: pool}
}

// Save inserts a single AuditRecord.
func (r *AuditRepository) Save(ctx context.Context, rec domain.AuditRecord) error {
	_, err := r.pool.Exec(ctx, insertAuditRecord,
		rec.ID,
		rec.UserID,
		rec.RequestID,
		rec.VerifiedAt,
		rec.Result.CPFValid,
		rec.Result.LivenessPass,
		rec.Result.LivenessScore,
		rec.Result.DOBExtracted,
		rec.Result.FaceMatch,
		rec.Result.Similarity,
		rec.Result.AgeConfirmed,
		rec.Result.Passed(),
		rec.Result.FailureReason,
	)
	if err != nil {
		return fmt.Errorf("postgres AuditRepository.Save: %w", err)
	}
	return nil
}
