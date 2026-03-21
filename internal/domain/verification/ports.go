package verification

import (
	"context"
	"time"
)

// FaceComparison holds the result of comparing two face images.
type FaceComparison struct {
	Matched    bool
	Similarity float32
}

// LivenessSessionResult holds the outcome of a Face Liveness challenge.
// ReferenceImage is the selfie captured by the browser SDK; it must be
// used once for face comparison and then discarded -- never stored.
type LivenessSessionResult struct {
	SessionID      string
	Confidence     float32
	IsLive         bool
	ReferenceImage []byte
}

// ExtractedIdentity holds the date of birth parsed from an ID document.
type ExtractedIdentity struct {
	DateOfBirth time.Time
	Extracted   bool
}

// FaceComparator compares the selfie from a liveness session with the
// photo in an identity document.
type FaceComparator interface {
	CompareFaces(ctx context.Context, sourceImage, targetImage []byte) (FaceComparison, error)
}

// LivenessDetector manages Rekognition Face Liveness sessions.
type LivenessDetector interface {
	CreateSession(ctx context.Context) (sessionID string, err error)
	GetSessionResult(ctx context.Context, sessionID string) (LivenessSessionResult, error)
}

// DOBExtractor extracts date-of-birth from an identity document image.
type DOBExtractor interface {
	ExtractDOB(ctx context.Context, documentImage []byte) (ExtractedIdentity, error)
}

// CPFValidator validates a CPF string via mod-11 checksum (no network calls).
type CPFValidator interface {
	Validate(cpf string) bool
}

// AuditRepository persists AuditRecord entities with no PII.
type AuditRepository interface {
	Save(ctx context.Context, record AuditRecord) error
}
