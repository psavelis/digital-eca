package mock

import (
	"context"

	domain "github.com/psavelis/digital-eca/internal/domain/verification"
)

// FaceComparatorAdapter is a deterministic stub for domain.FaceComparator.
// Activate with MOCK_AWS=true. Always reports a successful match.
type FaceComparatorAdapter struct {
	similarity float32
}

func NewFaceComparatorAdapter(similarity float32) *FaceComparatorAdapter {
	return &FaceComparatorAdapter{similarity: similarity}
}

func (a *FaceComparatorAdapter) CompareFaces(_ context.Context, _, _ []byte) (domain.FaceComparison, error) {
	return domain.FaceComparison{Matched: true, Similarity: a.similarity}, nil
}
