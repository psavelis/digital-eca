//go:build integration

// Package postgres_test contains integration tests for the AuditRepository
// that require a live PostgreSQL instance. Run with:
//
//	go test -tags integration -v ./internal/infrastructure/postgres/...
//
// The DB_DSN environment variable overrides the default local DSN.
package postgres_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	domain "github.com/psavelis/digital-eca/internal/domain/verification"
	"github.com/psavelis/digital-eca/internal/infrastructure/postgres"
)

// schema mirrors 001_create_audit_table.sql so the tests are self-contained
// and do not rely on the migration runner's working-directory resolution.
const schema = `
CREATE TABLE IF NOT EXISTS audit_records (
	id              UUID        PRIMARY KEY,
	user_id         TEXT        NOT NULL,
	request_id      TEXT        NOT NULL,
	verified_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	cpf_valid       BOOLEAN     NOT NULL DEFAULT FALSE,
	liveness_pass   BOOLEAN     NOT NULL DEFAULT FALSE,
	liveness_score  REAL        NOT NULL DEFAULT 0,
	dob_extracted   BOOLEAN     NOT NULL DEFAULT FALSE,
	face_match      BOOLEAN     NOT NULL DEFAULT FALSE,
	similarity      REAL        NOT NULL DEFAULT 0,
	age_confirmed   BOOLEAN     NOT NULL DEFAULT FALSE,
	passed          BOOLEAN     NOT NULL DEFAULT FALSE,
	failure_reason  TEXT        NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_audit_user_id     ON audit_records (user_id);
CREATE INDEX IF NOT EXISTS idx_audit_verified_at ON audit_records (verified_at DESC);`

// connectDB opens a pool and skips the test when PostgreSQL is unreachable.
// The caller owns the cleanup via t.Cleanup.
func connectDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://eca_user:changeme@localhost:5432/digital_eca?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Skipf("skipping integration test: cannot create pool: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("skipping integration test: PostgreSQL not reachable (%v). Start it with: docker compose up postgres", err)
	}

	if _, err := pool.Exec(ctx, schema); err != nil {
		pool.Close()
		t.Fatalf("failed to apply schema: %v", err)
	}

	t.Cleanup(pool.Close)
	return pool
}

// TestAuditRepository_Save_PassedVerification verifies that a fully-successful
// verification record is persisted with passed=true and the correct scores.
func TestAuditRepository_Save_PassedVerification(t *testing.T) {
	pool := connectDB(t)
	repo := postgres.NewAuditRepository(pool)
	ctx := context.Background()

	rec := domain.AuditRecord{
		ID:         uuid.New(),
		UserID:     "integ-user-pass",
		RequestID:  "integ-req-pass",
		VerifiedAt: time.Now().UTC(),
		Result: domain.VerificationResult{
			CPFValid:      true,
			LivenessPass:  true,
			LivenessScore: 97.2,
			DOBExtracted:  true,
			FaceMatch:     true,
			Similarity:    93.1,
			AgeConfirmed:  true,
			FailureReason: "",
		},
	}

	if err := repo.Save(ctx, rec); err != nil {
		t.Fatalf("Save returned unexpected error: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM audit_records WHERE id = $1", rec.ID)
	})

	var (
		passed    bool
		similarity float32
	)
	err := pool.QueryRow(ctx,
		"SELECT passed, similarity FROM audit_records WHERE id = $1", rec.ID,
	).Scan(&passed, &similarity)
	if err != nil {
		t.Fatalf("failed to query saved record: %v", err)
	}
	if !passed {
		t.Errorf("expected passed=true, got false")
	}
	if similarity < 93.0 || similarity > 93.2 {
		t.Errorf("expected similarity≈93.1, got %v", similarity)
	}
}

// TestAuditRepository_Save_FailedVerification verifies that a failed
// verification records passed=false and the correct failure_reason.
func TestAuditRepository_Save_FailedVerification(t *testing.T) {
	pool := connectDB(t)
	repo := postgres.NewAuditRepository(pool)
	ctx := context.Background()

	rec := domain.AuditRecord{
		ID:         uuid.New(),
		UserID:     "integ-user-fail",
		RequestID:  "integ-req-fail",
		VerifiedAt: time.Now().UTC(),
		Result: domain.VerificationResult{
			CPFValid:      false,
			FailureReason: "invalid CPF",
		},
	}

	if err := repo.Save(ctx, rec); err != nil {
		t.Fatalf("Save returned unexpected error: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM audit_records WHERE id = $1", rec.ID)
	})

	var (
		passed bool
		reason string
	)
	err := pool.QueryRow(ctx,
		"SELECT passed, failure_reason FROM audit_records WHERE id = $1", rec.ID,
	).Scan(&passed, &reason)
	if err != nil {
		t.Fatalf("failed to query saved record: %v", err)
	}
	if passed {
		t.Error("expected passed=false for failed verification")
	}
	if reason != "invalid CPF" {
		t.Errorf("expected failure_reason='invalid CPF', got %q", reason)
	}
}

// TestAuditRepository_NoPIIColumns asserts that the audit_records table
// contains no columns that could hold CPF numbers, names, document images,
// or biometric data — a structural requirement of LGPD Art. 46 and
// Lei n.º 15.211/2025 Art. 13.
func TestAuditRepository_NoPIIColumns(t *testing.T) {
	pool := connectDB(t)
	ctx := context.Background()

	var colCount int
	err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM   information_schema.columns
		WHERE  table_name  = 'audit_records'
		AND    column_name IN (
			'cpf', 'name', 'full_name', 'document_image',
			'selfie', 'biometric', 'photo', 'face_data'
		)
	`).Scan(&colCount)
	if err != nil {
		t.Fatalf("failed to query schema columns: %v", err)
	}
	if colCount > 0 {
		t.Errorf(
			"LGPD/ECA compliance violation: audit_records has %d PII column(s) that must not exist",
			colCount,
		)
	}
}

// TestAuditRepository_Save_DuplicateID verifies the PRIMARY KEY constraint
// prevents two records sharing the same UUID.
func TestAuditRepository_Save_DuplicateID(t *testing.T) {
	pool := connectDB(t)
	repo := postgres.NewAuditRepository(pool)
	ctx := context.Background()

	sharedID := uuid.New()
	base := domain.AuditRecord{
		ID:         sharedID,
		UserID:     "integ-dup-user",
		RequestID:  "integ-dup-req-1",
		VerifiedAt: time.Now().UTC(),
	}

	if err := repo.Save(ctx, base); err != nil {
		t.Fatalf("first Save failed: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM audit_records WHERE id = $1", sharedID)
	})

	dup := base
	dup.RequestID = "integ-dup-req-2"
	if err := repo.Save(ctx, dup); err == nil {
		t.Error("expected error on duplicate UUID (PRIMARY KEY constraint), got nil")
	}
}

// TestAuditRepository_Save_AllPipelineFlags verifies that every boolean flag
// in VerificationResult is round-tripped correctly through the repository.
func TestAuditRepository_Save_AllPipelineFlags(t *testing.T) {
	pool := connectDB(t)
	repo := postgres.NewAuditRepository(pool)
	ctx := context.Background()

	rec := domain.AuditRecord{
		ID:         uuid.New(),
		UserID:     "integ-flags-user",
		RequestID:  "integ-flags-req",
		VerifiedAt: time.Now().UTC(),
		Result: domain.VerificationResult{
			CPFValid:      true,
			LivenessPass:  true,
			LivenessScore: 91.5,
			DOBExtracted:  true,
			FaceMatch:     true,
			Similarity:    95.0,
			AgeConfirmed:  true,
		},
	}

	if err := repo.Save(ctx, rec); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM audit_records WHERE id = $1", rec.ID)
	})

	var (
		cpfValid, livenessPass, dobExtracted, faceMatch, ageConfirmed, passed bool
		livenessScore, similarity                                              float32
	)
	err := pool.QueryRow(ctx, `
		SELECT cpf_valid, liveness_pass, liveness_score,
		       dob_extracted, face_match, similarity,
		       age_confirmed, passed
		FROM   audit_records
		WHERE  id = $1
	`, rec.ID).Scan(
		&cpfValid, &livenessPass, &livenessScore,
		&dobExtracted, &faceMatch, &similarity,
		&ageConfirmed, &passed,
	)
	if err != nil {
		t.Fatalf("query failed: %v", err)
	}

	if !cpfValid {
		t.Error("cpf_valid should be true")
	}
	if !livenessPass {
		t.Error("liveness_pass should be true")
	}
	if livenessScore < 91.4 || livenessScore > 91.6 {
		t.Errorf("unexpected liveness_score: %v", livenessScore)
	}
	if !dobExtracted {
		t.Error("dob_extracted should be true")
	}
	if !faceMatch {
		t.Error("face_match should be true")
	}
	if similarity < 94.9 || similarity > 95.1 {
		t.Errorf("unexpected similarity: %v", similarity)
	}
	if !ageConfirmed {
		t.Error("age_confirmed should be true")
	}
	if !passed {
		t.Error("passed should be true when all flags are set")
	}
}
