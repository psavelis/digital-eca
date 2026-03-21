package rekognition

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rekognition"

	domain "github.com/psavelis/digital-eca/internal/domain/verification"
)

// LivenessAdapter implements the domain.LivenessDetector port.
// Two-step flow:
//  1. Server calls CreateSession -> returns sessionID
//  2. Browser SDK completes the challenge
//  3. Server calls GetSessionResult with the sessionID
type LivenessAdapter struct {
	client            *rekognition.Client
	livenessThreshold float32
}

// NewLivenessAdapter constructs the adapter.
func NewLivenessAdapter(client *rekognition.Client, livenessThreshold float32) *LivenessAdapter {
	return &LivenessAdapter{client: client, livenessThreshold: livenessThreshold}
}

// CreateSession creates a Rekognition Face Liveness session.
func (a *LivenessAdapter) CreateSession(ctx context.Context) (string, error) {
	output, err := a.client.CreateFaceLivenessSession(ctx, &rekognition.CreateFaceLivenessSessionInput{})
	if err != nil {
		return "", fmt.Errorf("rekognition CreateFaceLivenessSession: %w", err)
	}
	if output.SessionId == nil {
		return "", fmt.Errorf("rekognition CreateFaceLivenessSession: empty session ID")
	}
	return *output.SessionId, nil
}

// GetSessionResult fetches the result of a completed liveness challenge.
// The returned ReferenceImage must be used once and then discarded.
func (a *LivenessAdapter) GetSessionResult(
	ctx context.Context,
	sessionID string,
) (domain.LivenessSessionResult, error) {
	output, err := a.client.GetFaceLivenessSessionResults(ctx, &rekognition.GetFaceLivenessSessionResultsInput{
		SessionId: aws.String(sessionID),
	})
	if err != nil {
		return domain.LivenessSessionResult{}, fmt.Errorf("rekognition GetFaceLivenessSessionResults: %w", err)
	}

	confidence := aws.ToFloat32(output.Confidence)
	result := domain.LivenessSessionResult{
		SessionID:  sessionID,
		Confidence: confidence,
		IsLive:     confidence >= a.livenessThreshold,
	}

	if output.ReferenceImage != nil && output.ReferenceImage.Bytes != nil {
		img := make([]byte, len(output.ReferenceImage.Bytes))
		copy(img, output.ReferenceImage.Bytes)
		result.ReferenceImage = img
	}

	return result, nil
}
