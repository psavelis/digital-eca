package mock

import (
	"context"
	"time"

	domain "github.com/psavelis/digital-eca/internal/domain/verification"
)

// DOBExtractorAdapter is a deterministic stub for domain.DOBExtractor.
// Activate with MOCK_AWS=true. Returns a fixed date of birth.
type DOBExtractorAdapter struct {
	dob time.Time
}

func NewDOBExtractorAdapter(dob time.Time) *DOBExtractorAdapter {
	return &DOBExtractorAdapter{dob: dob}
}

func (a *DOBExtractorAdapter) ExtractDOB(_ context.Context, _ []byte) (domain.ExtractedIdentity, error) {
	return domain.ExtractedIdentity{DateOfBirth: a.dob, Extracted: true}, nil
}
