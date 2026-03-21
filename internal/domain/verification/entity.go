// Package verification contains the core domain model for age verification
// under Lei no 15.211/2025 (Digital ECA). No PII is retained after a
// verification attempt is resolved (LGPD Art. 46, ECA Art. 13).
package verification

import (
	"time"

	"github.com/google/uuid"
)

// VerificationResult is an immutable value object representing the pipeline
// outcome for a single age-verification attempt.
type VerificationResult struct {
	FaceMatch      bool
	Similarity     float32
	LivenessScore  float32
	LivenessPass   bool
	DOBExtracted   bool
	AgeConfirmed   bool   // true iff extracted age >= MinAge
	CPFValid       bool
	FailureReason  string // empty means success
}

// Passed reports whether all pipeline stages succeeded.
func (r VerificationResult) Passed() bool {
	return r.CPFValid &&
		r.LivenessPass &&
		r.FaceMatch &&
		r.DOBExtracted &&
		r.AgeConfirmed
}

// AuditRecord is persisted after every verification attempt.
// It contains no PII: user_id is an opaque platform identifier and no
// biometric data, CPF number, name, or document image is stored.
type AuditRecord struct {
	ID         uuid.UUID
	UserID     string
	VerifiedAt time.Time
	Result     VerificationResult
	RequestID  string
}

// NewAuditRecord constructs an AuditRecord with a new UUID and current UTC time.
func NewAuditRecord(userID, requestID string, result VerificationResult) AuditRecord {
	return AuditRecord{
		ID:         uuid.New(),
		UserID:     userID,
		VerifiedAt: time.Now().UTC(),
		Result:     result,
		RequestID:  requestID,
	}
}
