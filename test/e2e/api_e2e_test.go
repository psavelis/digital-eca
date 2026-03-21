//go:build e2e

// Package e2e_test contains end-to-end tests for the Digital ECA HTTP API.
// All AWS and database adapters are replaced by in-process stubs so that the
// full Gin routing, middleware, and handler stack can be exercised without any
// external infrastructure.
//
// Run with:
//
//	go test -tags e2e -v ./test/e2e/...
package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/psavelis/digital-eca/assets"
	appverification "github.com/psavelis/digital-eca/internal/application/verification"
	domain "github.com/psavelis/digital-eca/internal/domain/verification"
	ginrouter "github.com/psavelis/digital-eca/internal/infrastructure/http/gin"
)

// ── Stub adapters ─────────────────────────────────────────────────────────────

type stubCPF struct{ valid bool }

func (s *stubCPF) Validate(_ string) bool { return s.valid }

type stubLiveness struct {
	sessionID string
	result    domain.LivenessSessionResult
	err       error
}

func (s *stubLiveness) CreateSession(_ context.Context) (string, error) {
	return s.sessionID, s.err
}

func (s *stubLiveness) GetSessionResult(_ context.Context, _ string) (domain.LivenessSessionResult, error) {
	return s.result, s.err
}

type stubDOB struct {
	identity domain.ExtractedIdentity
	err      error
}

func (s *stubDOB) ExtractDOB(_ context.Context, _ []byte) (domain.ExtractedIdentity, error) {
	return s.identity, s.err
}

type stubFaces struct {
	comparison domain.FaceComparison
	err        error
}

func (s *stubFaces) CompareFaces(_ context.Context, _, _ []byte) (domain.FaceComparison, error) {
	return s.comparison, s.err
}

type stubAudit struct{}

func (s *stubAudit) Save(_ context.Context, _ domain.AuditRecord) error { return nil }

// ── Helpers ───────────────────────────────────────────────────────────────────

// newJPEG returns a minimal valid JPEG byte slice (detected by DetectContentType).
func newJPEG() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.White)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		panic("jpeg encode: " + err.Error())
	}
	return buf.Bytes()
}

// dob18 returns a date of birth exactly 18 years ago.
func dob18() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year()-18, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// dob17 returns a date of birth exactly 17 years ago.
func dob17() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year()-17, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// serverConfig collects everything needed to wire up a test server.
type serverConfig struct {
	cpfValid    bool
	sessionID   string
	liveness    domain.LivenessSessionResult
	livenessErr error
	identity    domain.ExtractedIdentity
	comparison  domain.FaceComparison
	// rps / burst let individual tests opt into a tighter rate limit.
	rps   float64
	burst int
}

func defaultConfig() serverConfig {
	return serverConfig{
		cpfValid:  true,
		sessionID: "test-session-id",
		liveness: domain.LivenessSessionResult{
			SessionID:      "test-session-id",
			Confidence:     95,
			IsLive:         true,
			ReferenceImage: newJPEG(),
		},
		identity: domain.ExtractedIdentity{
			DateOfBirth: dob18(),
			Extracted:   true,
		},
		comparison: domain.FaceComparison{Matched: true, Similarity: 95},
		rps:        1000,
		burst:      2000,
	}
}

func newTestServer(t *testing.T, cfg serverConfig) *httptest.Server {
	t.Helper()
	uc := appverification.NewVerifyAgeUseCase(
		&stubCPF{valid: cfg.cpfValid},
		&stubLiveness{sessionID: cfg.sessionID, result: cfg.liveness, err: cfg.livenessErr},
		&stubDOB{identity: cfg.identity},
		&stubFaces{comparison: cfg.comparison},
		&stubAudit{},
		appverification.Config{SimilarityThreshold: 90, LivenessThreshold: 90, MinAge: 18},
	)
	r := ginrouter.NewRouter(uc, assets.FS, cfg.rps, cfg.burst)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

// buildDocumentBody constructs a multipart/form-data body for POST /v1/verify/document.
func buildDocumentBody(t *testing.T, sessionID, userID, cpf string, doc []byte) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	_ = w.WriteField("session_id", sessionID)
	_ = w.WriteField("user_id", userID)
	_ = w.WriteField("cpf", cpf)
	if doc != nil {
		fw, err := w.CreateFormFile("id_document", "doc.jpg")
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		_, _ = fw.Write(doc)
	}
	w.Close()
	return body, w.FormDataContentType()
}

// ── Tests: GET /health ────────────────────────────────────────────────────────

func TestHealth_ReturnsOK(t *testing.T) {
	srv := newTestServer(t, defaultConfig())

	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("expected status=ok, got %q", body["status"])
	}
}

// ── Tests: GET / ──────────────────────────────────────────────────────────────

func TestIndex_ServesHTML(t *testing.T) {
	srv := newTestServer(t, defaultConfig())

	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "text/html") {
		t.Errorf("expected text/html content-type, got %q", ct)
	}
}

// ── Tests: POST /v1/verify/session ───────────────────────────────────────────

func TestCreateSession_Returns201(t *testing.T) {
	srv := newTestServer(t, defaultConfig())

	resp, err := http.Post(srv.URL+"/v1/verify/session", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /v1/verify/session: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected 201, got %d", resp.StatusCode)
	}

	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["session_id"] == "" {
		t.Error("expected non-empty session_id in response")
	}
}

func TestCreateSession_LivenessError_Returns500(t *testing.T) {
	cfg := defaultConfig()
	cfg.livenessErr = &livenessError{"rekognition unreachable"}
	srv := newTestServer(t, cfg)

	resp, err := http.Post(srv.URL+"/v1/verify/session", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /v1/verify/session: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", resp.StatusCode)
	}
}

// livenessError is a simple error type for the liveness stub.
type livenessError struct{ msg string }

func (e *livenessError) Error() string { return e.msg }

// ── Tests: POST /v1/verify/document ──────────────────────────────────────────

func TestVerifyDocument_MissingFields_Returns400(t *testing.T) {
	srv := newTestServer(t, defaultConfig())

	// session_id, user_id, cpf all missing — only a partial document upload.
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	w.Close()

	resp, err := http.Post(srv.URL+"/v1/verify/document", w.FormDataContentType(), body)
	if err != nil {
		t.Fatalf("POST /v1/verify/document: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestVerifyDocument_NoDocument_Returns400(t *testing.T) {
	srv := newTestServer(t, defaultConfig())

	// Fields present but no file attached.
	body, ct := buildDocumentBody(t, "sess-1", "user-1", "11144477735", nil)

	resp, err := http.Post(srv.URL+"/v1/verify/document", ct, body)
	if err != nil {
		t.Fatalf("POST /v1/verify/document: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestVerifyDocument_InvalidMIMEType_Returns415(t *testing.T) {
	srv := newTestServer(t, defaultConfig())

	// Plain text is not an allowed MIME type.
	body, ct := buildDocumentBody(t, "sess-1", "user-1", "11144477735",
		[]byte("this is not an image"))

	resp, err := http.Post(srv.URL+"/v1/verify/document", ct, body)
	if err != nil {
		t.Fatalf("POST /v1/verify/document: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("expected 415, got %d", resp.StatusCode)
	}
}

func TestVerifyDocument_FileTooLarge_Returns413(t *testing.T) {
	srv := newTestServer(t, defaultConfig())

	// Create a 6 MB payload (above the 5 MB limit).  The first bytes are
	// JPEG magic bytes so the upload reaches the size check.
	big := make([]byte, 6*1024*1024)
	copy(big, []byte{0xFF, 0xD8, 0xFF, 0xE0}) // JPEG magic

	body, ct := buildDocumentBody(t, "sess-1", "user-1", "11144477735", big)

	resp, err := http.Post(srv.URL+"/v1/verify/document", ct, body)
	if err != nil {
		t.Fatalf("POST /v1/verify/document: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("expected 413, got %d", resp.StatusCode)
	}
}

func TestVerifyDocument_HappyPath_Returns200Passed(t *testing.T) {
	srv := newTestServer(t, defaultConfig())

	body, ct := buildDocumentBody(t, "test-session-id", "user-happy", "11144477735", newJPEG())

	resp, err := http.Post(srv.URL+"/v1/verify/document", ct, body)
	if err != nil {
		t.Fatalf("POST /v1/verify/document: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var result appverification.VerifyAgeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !result.Passed {
		t.Errorf("expected Passed=true, got FailureReason=%q", result.FailureReason)
	}
	if result.AuditID == "" {
		t.Error("expected non-empty AuditID")
	}
}

func TestVerifyDocument_InvalidCPF_Returns403(t *testing.T) {
	cfg := defaultConfig()
	cfg.cpfValid = false
	srv := newTestServer(t, cfg)

	body, ct := buildDocumentBody(t, "test-session-id", "user-badcpf", "00000000000", newJPEG())

	resp, err := http.Post(srv.URL+"/v1/verify/document", ct, body)
	if err != nil {
		t.Fatalf("POST /v1/verify/document: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403, got %d", resp.StatusCode)
	}

	var result appverification.VerifyAgeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Passed {
		t.Error("expected Passed=false for invalid CPF")
	}
}

func TestVerifyDocument_LivenessFailure_Returns403(t *testing.T) {
	cfg := defaultConfig()
	cfg.liveness = domain.LivenessSessionResult{
		SessionID:  "test-session-id",
		Confidence: 40,
		IsLive:     false,
	}
	srv := newTestServer(t, cfg)

	body, ct := buildDocumentBody(t, "test-session-id", "user-liveness", "11144477735", newJPEG())

	resp, err := http.Post(srv.URL+"/v1/verify/document", ct, body)
	if err != nil {
		t.Fatalf("POST /v1/verify/document: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403, got %d", resp.StatusCode)
	}

	var result appverification.VerifyAgeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Passed {
		t.Error("expected Passed=false on liveness failure")
	}
}

func TestVerifyDocument_FaceMismatch_Returns403(t *testing.T) {
	cfg := defaultConfig()
	cfg.comparison = domain.FaceComparison{Matched: false, Similarity: 55}
	srv := newTestServer(t, cfg)

	body, ct := buildDocumentBody(t, "test-session-id", "user-facemix", "11144477735", newJPEG())

	resp, err := http.Post(srv.URL+"/v1/verify/document", ct, body)
	if err != nil {
		t.Fatalf("POST /v1/verify/document: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403, got %d", resp.StatusCode)
	}

	var result appverification.VerifyAgeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Passed {
		t.Error("expected Passed=false on face mismatch")
	}
}

func TestVerifyDocument_Underage_Returns403(t *testing.T) {
	cfg := defaultConfig()
	cfg.identity = domain.ExtractedIdentity{DateOfBirth: dob17(), Extracted: true}
	srv := newTestServer(t, cfg)

	body, ct := buildDocumentBody(t, "test-session-id", "user-underage", "11144477735", newJPEG())

	resp, err := http.Post(srv.URL+"/v1/verify/document", ct, body)
	if err != nil {
		t.Fatalf("POST /v1/verify/document: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403, got %d", resp.StatusCode)
	}

	var result appverification.VerifyAgeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Passed {
		t.Error("expected Passed=false for underage person")
	}
	if result.AgeConfirmed {
		t.Error("expected AgeConfirmed=false for underage person")
	}
}

// ── Tests: Rate limiting ──────────────────────────────────────────────────────

func TestRateLimit_BlocksAfterBurst(t *testing.T) {
	// Use a burst of 1 and an extremely low refill rate so the second
	// request in a rapid sequence is reliably blocked.
	cfg := defaultConfig()
	cfg.rps = 0.0001 // 1 request per ~2.7 hours
	cfg.burst = 1
	srv := newTestServer(t, cfg)

	get := func() int {
		resp, err := http.Get(srv.URL + "/health")
		if err != nil {
			t.Fatalf("GET /health: %v", err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}

	first := get()
	if first != http.StatusOK {
		t.Errorf("expected first request to pass (200), got %d", first)
	}

	second := get()
	if second != http.StatusTooManyRequests {
		t.Errorf("expected second request to be rate-limited (429), got %d", second)
	}
}

// TestRequestID_PropagatedInResponse verifies that the X-Request-ID header
// is echoed back in the response when provided.
func TestRequestID_PropagatedInResponse(t *testing.T) {
	srv := newTestServer(t, defaultConfig())

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/health", nil)
	req.Header.Set("X-Request-ID", "trace-abc-123")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()

	got := resp.Header.Get("X-Request-ID")
	if got != "trace-abc-123" {
		t.Errorf("expected X-Request-ID=trace-abc-123, got %q", got)
	}
}

// TestRequestID_AutoGeneratedWhenAbsent verifies that the middleware generates
// a correlation ID when the client does not supply one.
func TestRequestID_AutoGeneratedWhenAbsent(t *testing.T) {
	srv := newTestServer(t, defaultConfig())

	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()

	got := resp.Header.Get("X-Request-ID")
	if got == "" {
		t.Error("expected server to generate X-Request-ID, got empty string")
	}
}
