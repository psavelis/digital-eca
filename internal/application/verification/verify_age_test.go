package verification

import (
	"context"
	"testing"
	"time"

	domain "github.com/psavelis/digital-eca/internal/domain/verification"
)

type mockCPF struct{ valid bool }

func (m *mockCPF) Validate(_ string) bool { return m.valid }

type mockLiveness struct {
	sessionID string
	result    domain.LivenessSessionResult
	err       error
}

func (m *mockLiveness) CreateSession(_ context.Context) (string, error) {
	return m.sessionID, m.err
}

func (m *mockLiveness) GetSessionResult(_ context.Context, _ string) (domain.LivenessSessionResult, error) {
	return m.result, m.err
}

type mockDOB struct {
	identity domain.ExtractedIdentity
	err      error
}

func (m *mockDOB) ExtractDOB(_ context.Context, _ []byte) (domain.ExtractedIdentity, error) {
	return m.identity, m.err
}

type mockFaces struct {
	comparison domain.FaceComparison
	err        error
}

func (m *mockFaces) CompareFaces(_ context.Context, _, _ []byte) (domain.FaceComparison, error) {
	return m.comparison, m.err
}

type mockAudit struct{ saved []domain.AuditRecord }

func (m *mockAudit) Save(_ context.Context, r domain.AuditRecord) error {
	m.saved = append(m.saved, r)
	return nil
}

var defaultCfg = Config{
	SimilarityThreshold: 90,
	LivenessThreshold:   90,
	MinAge:              18,
}

func dob18() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year()-18, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func dob17() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year()-17, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func happyCmd() VerifyAgeCommand {
	return VerifyAgeCommand{
		RequestID:         "req-1",
		UserID:            "user-abc",
		CPF:               "11144477735",
		LivenessSessionID: "session-1",
		DocumentImage:     []byte("fake-image"),
	}
}

func happyLiveness() domain.LivenessSessionResult {
	return domain.LivenessSessionResult{
		SessionID:      "session-1",
		Confidence:     95,
		IsLive:         true,
		ReferenceImage: []byte("selfie"),
	}
}

func TestVerifyAge_HappyPath(t *testing.T) {
	audit := &mockAudit{}
	uc := NewVerifyAgeUseCase(
		&mockCPF{valid: true},
		&mockLiveness{result: happyLiveness()},
		&mockDOB{identity: domain.ExtractedIdentity{DateOfBirth: dob18(), Extracted: true}},
		&mockFaces{comparison: domain.FaceComparison{Matched: true, Similarity: 95}},
		audit,
		defaultCfg,
	)
	resp, err := uc.Execute(context.Background(), happyCmd())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Passed {
		t.Errorf("expected Passed=true, got FailureReason=%q", resp.FailureReason)
	}
	if len(audit.saved) != 1 {
		t.Errorf("expected 1 audit record, got %d", len(audit.saved))
	}
}

func TestVerifyAge_InvalidCPF(t *testing.T) {
	uc := NewVerifyAgeUseCase(&mockCPF{valid: false}, &mockLiveness{}, &mockDOB{}, &mockFaces{}, &mockAudit{}, defaultCfg)
	resp, err := uc.Execute(context.Background(), happyCmd())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Passed {
		t.Error("expected Passed=false for invalid CPF")
	}
}

func TestVerifyAge_LivenessFailure(t *testing.T) {
	liveness := happyLiveness()
	liveness.Confidence = 50
	liveness.IsLive = false
	uc := NewVerifyAgeUseCase(&mockCPF{valid: true}, &mockLiveness{result: liveness}, &mockDOB{}, &mockFaces{}, &mockAudit{}, defaultCfg)
	resp, err := uc.Execute(context.Background(), happyCmd())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Passed {
		t.Error("expected Passed=false when liveness fails")
	}
}

func TestVerifyAge_DOBNotExtracted(t *testing.T) {
	uc := NewVerifyAgeUseCase(
		&mockCPF{valid: true},
		&mockLiveness{result: happyLiveness()},
		&mockDOB{identity: domain.ExtractedIdentity{Extracted: false}},
		&mockFaces{},
		&mockAudit{},
		defaultCfg,
	)
	resp, err := uc.Execute(context.Background(), happyCmd())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Passed {
		t.Error("expected Passed=false when DOB is not extracted")
	}
}

func TestVerifyAge_FaceMismatch(t *testing.T) {
	uc := NewVerifyAgeUseCase(
		&mockCPF{valid: true},
		&mockLiveness{result: happyLiveness()},
		&mockDOB{identity: domain.ExtractedIdentity{DateOfBirth: dob18(), Extracted: true}},
		&mockFaces{comparison: domain.FaceComparison{Matched: false, Similarity: 60}},
		&mockAudit{},
		defaultCfg,
	)
	resp, err := uc.Execute(context.Background(), happyCmd())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Passed {
		t.Error("expected Passed=false on face mismatch")
	}
}

func TestVerifyAge_Underage(t *testing.T) {
	uc := NewVerifyAgeUseCase(
		&mockCPF{valid: true},
		&mockLiveness{result: happyLiveness()},
		&mockDOB{identity: domain.ExtractedIdentity{DateOfBirth: dob17(), Extracted: true}},
		&mockFaces{comparison: domain.FaceComparison{Matched: true, Similarity: 95}},
		&mockAudit{},
		defaultCfg,
	)
	resp, err := uc.Execute(context.Background(), happyCmd())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Passed {
		t.Error("expected Passed=false for underage person")
	}
	if resp.AgeConfirmed {
		t.Error("expected AgeConfirmed=false for underage person")
	}
}

func TestAgeAt(t *testing.T) {
	cases := []struct {
		dob      time.Time
		now      time.Time
		expected int
	}{
		{time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), 25},
		{time.Date(2007, 3, 21, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 21, 0, 0, 0, 0, time.UTC), 19},
		{time.Date(2008, 3, 22, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 21, 0, 0, 0, 0, time.UTC), 17},
	}
	for _, tc := range cases {
		got := ageAt(tc.dob, tc.now)
		if got != tc.expected {
			t.Errorf("ageAt(%v, %v) = %d, want %d", tc.dob, tc.now, got, tc.expected)
		}
	}
}
