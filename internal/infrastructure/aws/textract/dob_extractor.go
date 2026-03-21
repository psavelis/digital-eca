// Package textract provides an AWS Textract AnalyzeID adapter.
package textract

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/textract"
	"github.com/aws/aws-sdk-go-v2/service/textract/types"

	domain "github.com/psavelis/digital-eca/internal/domain/verification"
)

// dateFormats lists date layouts that Textract returns for Brazilian docs.
var dateFormats = []string{
	"02/01/2006",
	"2006-01-02",
	"02-01-2006",
	"01/02/2006",
	"02/01/06",
}

// DOBExtractorAdapter implements domain.DOBExtractor via Textract AnalyzeID.
type DOBExtractorAdapter struct {
	client *textract.Client
}

// NewDOBExtractorAdapter constructs the adapter.
func NewDOBExtractorAdapter(client *textract.Client) *DOBExtractorAdapter {
	return &DOBExtractorAdapter{client: client}
}

// ExtractDOB calls Textract AnalyzeID and returns the DATE_OF_BIRTH field.
// All raw document text is discarded after the call.
func (a *DOBExtractorAdapter) ExtractDOB(
	ctx context.Context,
	documentImage []byte,
) (domain.ExtractedIdentity, error) {
	input := &textract.AnalyzeIDInput{
		DocumentPages: []types.Document{
			{Bytes: documentImage},
		},
	}

	output, err := a.client.AnalyzeID(ctx, input)
	if err != nil {
		return domain.ExtractedIdentity{}, fmt.Errorf("textract AnalyzeID: %w", err)
	}

	for _, doc := range output.IdentityDocuments {
		for _, field := range doc.IdentityDocumentFields {
			if field.Type == nil || field.ValueDetection == nil {
				continue
			}
			if aws.ToString(field.Type.Text) != "DATE_OF_BIRTH" {
				continue
			}
			raw := strings.TrimSpace(aws.ToString(field.ValueDetection.Text))
			dob, parsed := parseDOB(raw)
			if !parsed {
				return domain.ExtractedIdentity{Extracted: false}, nil
			}
			return domain.ExtractedIdentity{DateOfBirth: dob, Extracted: true}, nil
		}
	}
	return domain.ExtractedIdentity{Extracted: false}, nil
}

func parseDOB(s string) (time.Time, bool) {
	for _, layout := range dateFormats {
		t, err := time.Parse(layout, s)
		if err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}
