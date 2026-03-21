// Package rekognition provides AWS Rekognition adapters.
package rekognition

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rekognition"
	"github.com/aws/aws-sdk-go-v2/service/rekognition/types"

	domain "github.com/psavelis/digital-eca/internal/domain/verification"
)

// FaceComparatorAdapter implements the domain.FaceComparator port.
// The AWS client is created once at startup and injected here.
type FaceComparatorAdapter struct {
	client    *rekognition.Client
	threshold float32
}

// NewFaceComparatorAdapter constructs the adapter.
func NewFaceComparatorAdapter(client *rekognition.Client, similarityThreshold float32) *FaceComparatorAdapter {
	return &FaceComparatorAdapter{client: client, threshold: similarityThreshold}
}

// CompareFaces calls Rekognition CompareFaces.
// sourceImage is the selfie; targetImage is the ID document scan.
func (a *FaceComparatorAdapter) CompareFaces(
	ctx context.Context,
	sourceImage, targetImage []byte,
) (domain.FaceComparison, error) {
	threshold := a.threshold
	input := &rekognition.CompareFacesInput{
		SourceImage:         &types.Image{Bytes: sourceImage},
		TargetImage:         &types.Image{Bytes: targetImage},
		SimilarityThreshold: &threshold,
	}

	output, err := a.client.CompareFaces(ctx, input)
	if err != nil {
		return domain.FaceComparison{}, fmt.Errorf("rekognition CompareFaces: %w", err)
	}
	if len(output.FaceMatches) == 0 {
		return domain.FaceComparison{Matched: false, Similarity: 0}, nil
	}
	similarity := aws.ToFloat32(output.FaceMatches[0].Similarity)
	return domain.FaceComparison{
		Matched:    similarity >= a.threshold,
		Similarity: similarity,
	}, nil
}
