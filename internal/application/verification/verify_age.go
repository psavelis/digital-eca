// Package verification provides the application-layer use cases for the
// Digital ECA age-verification pipeline.
package verification

import (
	"context"
	"fmt"
	"time"

	domain "github.com/psavelis/digital-eca/internal/domain/verification"
)

// Config holds tunable thresholds for the verification pipeline.
type Config struct {
	SimilarityThreshold float32
	LivenessThreshold   float32
	MinAge              int
}

// VerifyAgeUseCase orchestrates the full pipeline:
//  1. CPF checksum validation
//  2. Liveness session result fetch
//  3. DOB extraction from ID document (Textract AnalyzeID)
//  4. Face comparison (selfie vs ID photo)
//  5. Age computation from extracted DOB
//  6. Audit record persistence (no PII)
type VerifyAgeUseCase struct {
	cpf      domain.CPFValidator
	liveness domain.LivenessDetector
	dob      domain.DOBExtractor
	faces    domain.FaceComparator
	audit    domain.AuditRepository
	cfg      Config
}

// NewVerifyAgeUseCase constructs the use case with all required ports.
func NewVerifyAgeUseCase(
	cpf domain.CPFValidator,
	liveness domain.LivenessDetector,
	dob domain.DOBExtractor,
	faces domain.FaceComparator,
	audit domain.AuditRepository,
	cfg Config,
) *VerifyAgeUseCase {
	if cpf == nil || liveness == nil || dob == nil || faces == nil || audit == nil {
		panic("digital-eca: VerifyAgeUseCase: all ports must be non-nil")
	}
	return &VerifyAgeUseCase{
		cpf:      cpf,
		liveness: liveness,
		dob:      dob,
		faces:    faces,
		audit:    audit,
		cfg:      cfg,
	}
}

// InitSession creates a new Face Liveness session.
func (u *VerifyAgeUseCase) InitSession(ctx context.Context, cmd InitSessionCommand) (InitSessionResponse, error) {
	sessionID, err := u.liveness.CreateSession(ctx)
	if err != nil {
		return InitSessionResponse{}, fmt.Errorf("creating liveness session: %w", err)
	}
	return InitSessionResponse{SessionID: sessionID}, nil
}

// Execute runs the full verification pipeline.
func (u *VerifyAgeUseCase) Execute(ctx context.Context, cmd VerifyAgeCommand) (VerifyAgeResponse, error) {
	result := domain.VerificationResult{}

	// Step 1 -- CPF checksum
	result.CPFValid = u.cpf.Validate(cmd.CPF)
	if !result.CPFValid {
		return u.fail(ctx, cmd, result, "invalid CPF")
	}

	// Step 2 -- Liveness
	livenessResult, err := u.liveness.GetSessionResult(ctx, cmd.LivenessSessionID)
	if err != nil {
		return u.fail(ctx, cmd, result, fmt.Sprintf("liveness fetch error: %v", err))
	}
	// Discard selfie bytes on every exit path -- never stored (LGPD Art. 46).
	defer func() { livenessResult.ReferenceImage = nil }()

	result.LivenessScore = livenessResult.Confidence
	result.LivenessPass = livenessResult.IsLive && livenessResult.Confidence >= u.cfg.LivenessThreshold
	if !result.LivenessPass {
		return u.fail(ctx, cmd, result, "liveness check failed")
	}

	// Step 3 -- DOB extraction
	identity, err := u.dob.ExtractDOB(ctx, cmd.DocumentImage)
	if err != nil {
		return u.fail(ctx, cmd, result, fmt.Sprintf("DOB extraction error: %v", err))
	}
	result.DOBExtracted = identity.Extracted
	if !result.DOBExtracted {
		return u.fail(ctx, cmd, result, "date of birth not found in document")
	}

	// Step 4 -- Face comparison: selfie (from liveness) vs. ID document
	comparison, err := u.faces.CompareFaces(ctx, livenessResult.ReferenceImage, cmd.DocumentImage)
	if err != nil {
		return u.fail(ctx, cmd, result, fmt.Sprintf("face comparison error: %v", err))
	}
	result.FaceMatch = comparison.Matched && comparison.Similarity >= u.cfg.SimilarityThreshold
	result.Similarity = comparison.Similarity
	if !result.FaceMatch {
		return u.fail(ctx, cmd, result, "face mismatch")
	}

	// Step 5 -- Age computation
	age := ageAt(identity.DateOfBirth, time.Now().UTC())
	result.AgeConfirmed = age >= u.cfg.MinAge
	if !result.AgeConfirmed {
		return u.fail(ctx, cmd, result, "person is under minimum age")
	}

	return u.save(ctx, cmd, result)
}

// save persists a passing audit record and returns the success response.
// Audit failures are best-effort: they must not block a verified user.
func (u *VerifyAgeUseCase) save(ctx context.Context, cmd VerifyAgeCommand, result domain.VerificationResult) (VerifyAgeResponse, error) {
	record := domain.NewAuditRecord(cmd.UserID, cmd.RequestID, result)
	_ = u.audit.Save(ctx, record)
	return VerifyAgeResponse{
		AuditID:       record.ID.String(),
		Passed:        true,
		AgeConfirmed:  true,
		FaceMatch:     true,
		Similarity:    result.Similarity,
		LivenessScore: result.LivenessScore,
	}, nil
}

func (u *VerifyAgeUseCase) fail(
	ctx context.Context,
	cmd VerifyAgeCommand,
	result domain.VerificationResult,
	reason string,
) (VerifyAgeResponse, error) {
	result.FailureReason = reason
	record := domain.NewAuditRecord(cmd.UserID, cmd.RequestID, result)
	_ = u.audit.Save(ctx, record)
	return VerifyAgeResponse{
		AuditID:       record.ID.String(),
		Passed:        false,
		AgeConfirmed:  result.AgeConfirmed,
		FaceMatch:     result.FaceMatch,
		Similarity:    result.Similarity,
		LivenessScore: result.LivenessScore,
		FailureReason: reason,
	}, nil
}

// ageAt computes the number of full years between dob and now.
func ageAt(dob, now time.Time) int {
	years := now.Year() - dob.Year()
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		years--
	}
	return years
}
