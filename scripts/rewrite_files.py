#!/usr/bin/env python3
"""Rewrites Go source files that were corrupted during creation.

The create_file tool produced files where newlines inside multi-line string
literals were replaced with tabs when Unicode characters (em-dashes) were
present in the content. This script rewrites those files with correct content.
"""
import os

BASE = "/Users/psavelis/github.com/psavelis/digital-eca"


def write(rel_path, content):
    path = os.path.join(BASE, rel_path)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as f:
        f.write(content)
    lines = open(path).readlines()
    print(f"OK  {rel_path} ({len(lines)} lines)")


# ============================================================
# cmd/api/main.go
# ============================================================
write("cmd/api/main.go", """\
// Command api is the entrypoint for the Digital ECA age-verification service.
package main

import (
\t"context"
\t"fmt"
\t"log"
\t"net/http"
\t"os"
\t"os/signal"
\t"strconv"
\t"syscall"
\t"time"

\tawsconfig "github.com/aws/aws-sdk-go-v2/config"
\t"github.com/aws/aws-sdk-go-v2/service/rekognition"
\t"github.com/aws/aws-sdk-go-v2/service/textract"
\t"github.com/jackc/pgx/v5/pgxpool"
\t"github.com/joho/godotenv"

\t"github.com/psavelis/digital-eca/assets"
\tappverification "github.com/psavelis/digital-eca/internal/application/verification"
\t"github.com/psavelis/digital-eca/internal/domain/verification/cpf"
\trekognitionadapter "github.com/psavelis/digital-eca/internal/infrastructure/aws/rekognition"
\ttextractadapter "github.com/psavelis/digital-eca/internal/infrastructure/aws/textract"
\tginrouter "github.com/psavelis/digital-eca/internal/infrastructure/http/gin"
\t"github.com/psavelis/digital-eca/internal/infrastructure/postgres"
)

func main() {
\t_ = godotenv.Load()
\tcfg := mustLoadConfig()
\tctx := context.Background()

\tawsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.awsRegion))
\tif err != nil {
\t\tlog.Fatalf("failed to load AWS config: %v", err)
\t}
\trekClient := rekognition.NewFromConfig(awsCfg)
\ttxtClient := textract.NewFromConfig(awsCfg)

\tpool, err := pgxpool.New(ctx, cfg.dbDSN)
\tif err != nil {
\t\tlog.Fatalf("failed to create postgres pool: %v", err)
\t}
\tdefer pool.Close()

\tif err := pool.Ping(ctx); err != nil {
\t\tlog.Fatalf("postgres ping failed: %v", err)
\t}
\tlog.Println("postgres: connected")

\tif err := runMigrations(cfg.dbDSN); err != nil {
\t\tlog.Fatalf("database migration failed: %v", err)
\t}

\tlivenessAdapter := rekognitionadapter.NewLivenessAdapter(rekClient, cfg.livenessThreshold)
\tfaceAdapter := rekognitionadapter.NewFaceComparatorAdapter(rekClient, cfg.similarityThreshold)
\tdobAdapter := textractadapter.NewDOBExtractorAdapter(txtClient)
\tauditRepo := postgres.NewAuditRepository(pool)
\tcpfValidator := cpf.New()

\tucCfg := appverification.Config{
\t\tSimilarityThreshold: cfg.similarityThreshold,
\t\tLivenessThreshold:   cfg.livenessThreshold,
\t\tMinAge:              cfg.minAge,
\t}
\tuc := appverification.NewVerifyAgeUseCase(
\t\tcpfValidator,
\t\tlivenessAdapter,
\t\tdobAdapter,
\t\tfaceAdapter,
\t\tauditRepo,
\t\tucCfg,
\t)

\trouter := ginrouter.NewRouter(uc, assets.FS, cfg.rateLimitRPS, cfg.rateLimitBurst)
\tsrv := &http.Server{
\t\tAddr:         fmt.Sprintf(":%s", cfg.port),
\t\tHandler:      router,
\t\tReadTimeout:  30 * time.Second,
\t\tWriteTimeout: 60 * time.Second,
\t\tIdleTimeout:  120 * time.Second,
\t}

\tquit := make(chan os.Signal, 1)
\tsignal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

\tgo func() {
\t\tlog.Printf("server listening on :%s", cfg.port)
\t\tif err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
\t\t\tlog.Fatalf("server error: %v", err)
\t\t}
\t}()

\t<-quit
\tlog.Println("shutting down gracefully...")
\tshutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
\tdefer cancel()
\tif err := srv.Shutdown(shutdownCtx); err != nil {
\t\tlog.Fatalf("forced shutdown: %v", err)
\t}
\tlog.Println("server stopped")
}

type appConfig struct {
\tport                string
\tawsRegion           string
\tdbDSN               string
\tsimilarityThreshold float32
\tlivenessThreshold   float32
\tminAge              int
\trateLimitRPS        float64
\trateLimitBurst      int
}

func mustLoadConfig() appConfig {
\treturn appConfig{
\t\tport:                envOr("PORT", "8080"),
\t\tawsRegion:           envOr("AWS_REGION", "us-east-1"),
\t\tdbDSN:               mustEnv("DB_DSN"),
\t\tsimilarityThreshold: float32(mustFloat("SIMILARITY_THRESHOLD", 90.0)),
\t\tlivenessThreshold:   float32(mustFloat("LIVENESS_THRESHOLD", 90.0)),
\t\tminAge:              mustInt("MIN_AGE", 18),
\t\trateLimitRPS:        mustFloat("RATE_LIMIT_RPS", 5.0),
\t\trateLimitBurst:      mustInt("RATE_LIMIT_BURST", 10),
\t}
}

func envOr(key, fallback string) string {
\tif v := os.Getenv(key); v != "" {
\t\treturn v
\t}
\treturn fallback
}

func mustEnv(key string) string {
\tv := os.Getenv(key)
\tif v == "" {
\t\tlog.Fatalf("required environment variable %q is not set", key)
\t}
\treturn v
}

func mustFloat(key string, fallback float64) float64 {
\tv := os.Getenv(key)
\tif v == "" {
\t\treturn fallback
\t}
\tf, err := strconv.ParseFloat(v, 64)
\tif err != nil {
\t\tlog.Fatalf("invalid value for %q: %v", key, err)
\t}
\treturn f
}

func mustInt(key string, fallback int) int {
\tv := os.Getenv(key)
\tif v == "" {
\t\treturn fallback
\t}
\ti, err := strconv.Atoi(v)
\tif err != nil {
\t\tlog.Fatalf("invalid value for %q: %v", key, err)
\t}
\treturn i
}
""")

# ============================================================
# cmd/api/migrate.go
# ============================================================
write("cmd/api/migrate.go", """\
package main

import (
\t"errors"
\t"fmt"

\t"github.com/golang-migrate/migrate/v4"
\t_ "github.com/golang-migrate/migrate/v4/database/postgres"
\t_ "github.com/golang-migrate/migrate/v4/source/file"
)

// runMigrations applies all pending SQL migrations.
// It treats "no change" as success.
func runMigrations(dsn string) error {
\tm, err := migrate.New("file://internal/infrastructure/postgres/migrations", dsn)
\tif err != nil {
\t\treturn fmt.Errorf("migrate.New: %w", err)
\t}
\tdefer m.Close()

\tif err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
\t\treturn fmt.Errorf("migrate.Up: %w", err)
\t}
\treturn nil
}
""")

# ============================================================
# assets/assets.go
# ============================================================
write("assets/assets.go", """\
// Package assets embeds the static web frontend.
// The //go:embed directive cannot use ".." path components so the embed
// declaration lives at the module root level in this package.
package assets

import "embed"

// FS holds the embedded web/ directory tree.
//
//go:embed web
var FS embed.FS
""")

# ============================================================
# internal/domain/verification/entity.go
# ============================================================
write("internal/domain/verification/entity.go", """\
// Package verification contains the core domain model for age verification
// under Lei no 15.211/2025 (Digital ECA). No PII is retained after a
// verification attempt is resolved (LGPD Art. 46, ECA Art. 13).
package verification

import (
\t"time"

\t"github.com/google/uuid"
)

// VerificationResult is an immutable value object representing the pipeline
// outcome for a single age-verification attempt.
type VerificationResult struct {
\tFaceMatch      bool
\tSimilarity     float32
\tLivenessScore  float32
\tLivenessPass   bool
\tDOBExtracted   bool
\tAgeConfirmed   bool   // true iff extracted age >= MinAge
\tCPFValid       bool
\tFailureReason  string // empty means success
}

// Passed reports whether all pipeline stages succeeded.
func (r VerificationResult) Passed() bool {
\treturn r.CPFValid &&
\t\tr.LivenessPass &&
\t\tr.FaceMatch &&
\t\tr.DOBExtracted &&
\t\tr.AgeConfirmed
}

// AuditRecord is persisted after every verification attempt.
// It contains no PII: user_id is an opaque platform identifier and no
// biometric data, CPF number, name, or document image is stored.
type AuditRecord struct {
\tID         uuid.UUID
\tUserID     string
\tVerifiedAt time.Time
\tResult     VerificationResult
\tRequestID  string
}

// NewAuditRecord constructs an AuditRecord with a new UUID and current UTC time.
func NewAuditRecord(userID, requestID string, result VerificationResult) AuditRecord {
\treturn AuditRecord{
\t\tID:         uuid.New(),
\t\tUserID:     userID,
\t\tVerifiedAt: time.Now().UTC(),
\t\tResult:     result,
\t\tRequestID:  requestID,
\t}
}
""")

# ============================================================
# internal/domain/verification/ports.go
# ============================================================
write("internal/domain/verification/ports.go", """\
package verification

import (
\t"context"
\t"time"
)

// FaceComparison holds the result of comparing two face images.
type FaceComparison struct {
\tMatched    bool
\tSimilarity float32
}

// LivenessSessionResult holds the outcome of a Face Liveness challenge.
// ReferenceImage is the selfie captured by the browser SDK; it must be
// used once for face comparison and then discarded -- never stored.
type LivenessSessionResult struct {
\tSessionID      string
\tConfidence     float32
\tIsLive         bool
\tReferenceImage []byte
}

// ExtractedIdentity holds the date of birth parsed from an ID document.
type ExtractedIdentity struct {
\tDateOfBirth time.Time
\tExtracted   bool
}

// FaceComparator compares the selfie from a liveness session with the
// photo in an identity document.
type FaceComparator interface {
\tCompareFaces(ctx context.Context, sourceImage, targetImage []byte) (FaceComparison, error)
}

// LivenessDetector manages Rekognition Face Liveness sessions.
type LivenessDetector interface {
\tCreateSession(ctx context.Context) (sessionID string, err error)
\tGetSessionResult(ctx context.Context, sessionID string) (LivenessSessionResult, error)
}

// DOBExtractor extracts date-of-birth from an identity document image.
type DOBExtractor interface {
\tExtractDOB(ctx context.Context, documentImage []byte) (ExtractedIdentity, error)
}

// CPFValidator validates a CPF string via mod-11 checksum (no network calls).
type CPFValidator interface {
\tValidate(cpf string) bool
}

// AuditRepository persists AuditRecord entities with no PII.
type AuditRepository interface {
\tSave(ctx context.Context, record AuditRecord) error
}
""")

# ============================================================
# internal/domain/verification/cpf/validator.go
# ============================================================
write("internal/domain/verification/cpf/validator.go", """\
// Package cpf provides pure-Go validation of Brazilian CPF numbers using the
// official mod-11 check-digit algorithm. No network calls; safe for concurrent use.
package cpf

import (
\t"regexp"
\t"strings"
)

var nonDigit = regexp.MustCompile(`\\D`)

// Validator implements the domain CPFValidator port.
type Validator struct{}

// New returns a zero-allocation CPF Validator.
func New() *Validator { return &Validator{} }

// Validate returns true when cpf has exactly 11 digits that pass both
// check-digit validations. Formatting characters (dots, hyphens) are stripped.
// All-same-digit sequences are rejected (e.g. "00000000000").
func (v *Validator) Validate(cpf string) bool {
\tdigits := nonDigit.ReplaceAllString(strings.TrimSpace(cpf), "")
\tif len(digits) != 11 {
\t\treturn false
\t}
\tif allSame(digits) {
\t\treturn false
\t}
\treturn checkDigit(digits, 9) && checkDigit(digits, 10)
}

func checkDigit(digits string, pos int) bool {
\tsum := 0
\tweight := pos + 1
\tfor i := 0; i < pos; i++ {
\t\tsum += int(digits[i]-'0') * weight
\t\tweight--
\t}
\tremainder := (sum * 10) % 11
\tif remainder == 10 || remainder == 11 {
\t\tremainder = 0
\t}
\treturn remainder == int(digits[pos]-'0')
}

func allSame(s string) bool {
\tfor i := 1; i < len(s); i++ {
\t\tif s[i] != s[0] {
\t\t\treturn false
\t\t}
\t}
\treturn true
}
""")

# ============================================================
# internal/domain/verification/cpf/validator_test.go
# ============================================================
write("internal/domain/verification/cpf/validator_test.go", """\
package cpf

import "testing"

func TestValidate(t *testing.T) {
\tv := New()

\tvalid := []struct {
\t\tname  string
\t\tinput string
\t}{
\t\t{"plain digits", "11144477735"},
\t\t{"formatted", "111.444.777-35"},
\t\t{"another valid", "52998224725"},
\t}

\tinvalid := []struct {
\t\tname  string
\t\tinput string
\t}{
\t\t{"all zeros", "00000000000"},
\t\t{"all ones", "11111111111"},
\t\t{"bad check digit 1", "11144477730"},
\t\t{"bad check digit 2", "52998224720"},
\t\t{"too short", "1234567890"},
\t\t{"too long", "123456789000"},
\t\t{"empty", ""},
\t\t{"letters", "abc.def.ghi-jk"},
\t}

\tfor _, tc := range valid {
\t\tt.Run("valid/"+tc.name, func(t *testing.T) {
\t\t\tif !v.Validate(tc.input) {
\t\t\t\tt.Errorf("expected %q to be valid", tc.input)
\t\t\t}
\t\t})
\t}

\tfor _, tc := range invalid {
\t\tt.Run("invalid/"+tc.name, func(t *testing.T) {
\t\t\tif v.Validate(tc.input) {
\t\t\t\tt.Errorf("expected %q to be invalid", tc.input)
\t\t\t}
\t\t})
\t}
}
""")

# ============================================================
# internal/application/verification/commands.go
# ============================================================
write("internal/application/verification/commands.go", """\
package verification

// InitSessionCommand is the input DTO for creating a Face Liveness session.
type InitSessionCommand struct {
\tRequestID string
}

// InitSessionResponse is returned to the frontend after a liveness session
// is created. The SessionID is forwarded to the browser AWS Amplify SDK.
type InitSessionResponse struct {
\tSessionID string `json:"session_id"`
}

// VerifyAgeCommand is the input DTO for the age-verification pipeline.
// DocumentImage bytes are processed entirely in memory and must never be
// stored or logged (LGPD Art. 46).
type VerifyAgeCommand struct {
\tRequestID         string
\tUserID            string
\tCPF               string
\tLivenessSessionID string
\tDocumentImage     []byte
}
""")

# ============================================================
# internal/application/verification/responses.go
# ============================================================
write("internal/application/verification/responses.go", """\
package verification

// VerifyAgeResponse is the output DTO returned after the pipeline completes.
// No PII is included.
type VerifyAgeResponse struct {
\tAuditID       string  `json:"audit_id"`
\tPassed        bool    `json:"passed"`
\tAgeConfirmed  bool    `json:"age_confirmed"`
\tFaceMatch     bool    `json:"face_match"`
\tSimilarity    float32 `json:"similarity"`
\tLivenessScore float32 `json:"liveness_score"`
\tFailureReason string  `json:"failure_reason,omitempty"`
}
""")

# ============================================================
# internal/application/verification/verify_age.go
# ============================================================
write("internal/application/verification/verify_age.go", """\
// Package verification provides the application-layer use cases for the
// Digital ECA age-verification pipeline.
package verification

import (
\t"context"
\t"fmt"
\t"time"

\tdomain "github.com/psavelis/digital-eca/internal/domain/verification"
)

// Config holds tunable thresholds for the verification pipeline.
type Config struct {
\tSimilarityThreshold float32
\tLivenessThreshold   float32
\tMinAge              int
}

// VerifyAgeUseCase orchestrates the full pipeline:
//  1. CPF checksum validation
//  2. Liveness session result fetch
//  3. DOB extraction from ID document (Textract AnalyzeID)
//  4. Face comparison (selfie vs ID photo)
//  5. Age computation from extracted DOB
//  6. Audit record persistence (no PII)
type VerifyAgeUseCase struct {
\tcpf      domain.CPFValidator
\tliveness domain.LivenessDetector
\tdob      domain.DOBExtractor
\tfaces    domain.FaceComparator
\taudit    domain.AuditRepository
\tcfg      Config
}

// NewVerifyAgeUseCase constructs the use case with all required ports.
func NewVerifyAgeUseCase(
\tcpf domain.CPFValidator,
\tliveness domain.LivenessDetector,
\tdob domain.DOBExtractor,
\tfaces domain.FaceComparator,
\taudit domain.AuditRepository,
\tcfg Config,
) *VerifyAgeUseCase {
\tif cpf == nil || liveness == nil || dob == nil || faces == nil || audit == nil {
\t\tpanic("digital-eca: VerifyAgeUseCase: all ports must be non-nil")
\t}
\treturn &VerifyAgeUseCase{
\t\tcpf:      cpf,
\t\tliveness: liveness,
\t\tdob:      dob,
\t\tfaces:    faces,
\t\taudit:    audit,
\t\tcfg:      cfg,
\t}
}

// InitSession creates a new Face Liveness session.
func (u *VerifyAgeUseCase) InitSession(ctx context.Context, cmd InitSessionCommand) (InitSessionResponse, error) {
\tsessionID, err := u.liveness.CreateSession(ctx)
\tif err != nil {
\t\treturn InitSessionResponse{}, fmt.Errorf("creating liveness session: %w", err)
\t}
\treturn InitSessionResponse{SessionID: sessionID}, nil
}

// Execute runs the full verification pipeline.
func (u *VerifyAgeUseCase) Execute(ctx context.Context, cmd VerifyAgeCommand) (VerifyAgeResponse, error) {
\tresult := domain.VerificationResult{}

\t// Step 1 -- CPF checksum
\tresult.CPFValid = u.cpf.Validate(cmd.CPF)
\tif !result.CPFValid {
\t\treturn u.fail(ctx, cmd, result, "invalid CPF")
\t}

\t// Step 2 -- Liveness
\tlivenessResult, err := u.liveness.GetSessionResult(ctx, cmd.LivenessSessionID)
\tif err != nil {
\t\treturn u.fail(ctx, cmd, result, fmt.Sprintf("liveness fetch error: %v", err))
\t}
\tresult.LivenessScore = livenessResult.Confidence
\tresult.LivenessPass = livenessResult.IsLive && livenessResult.Confidence >= u.cfg.LivenessThreshold
\tif !result.LivenessPass {
\t\tlivenessResult.ReferenceImage = nil
\t\treturn u.fail(ctx, cmd, result, "liveness check failed")
\t}

\t// Step 3 -- DOB extraction
\tidentity, err := u.dob.ExtractDOB(ctx, cmd.DocumentImage)
\tif err != nil {
\t\tlivenessResult.ReferenceImage = nil
\t\treturn u.fail(ctx, cmd, result, fmt.Sprintf("DOB extraction error: %v", err))
\t}
\tresult.DOBExtracted = identity.Extracted
\tif !result.DOBExtracted {
\t\tlivenessResult.ReferenceImage = nil
\t\treturn u.fail(ctx, cmd, result, "date of birth not found in document")
\t}

\t// Step 4 -- Face comparison: selfie (from liveness) vs. ID document
\tcomparison, err := u.faces.CompareFaces(ctx, livenessResult.ReferenceImage, cmd.DocumentImage)
\t// Discard selfie bytes immediately after use.
\tlivenessResult.ReferenceImage = nil
\tif err != nil {
\t\treturn u.fail(ctx, cmd, result, fmt.Sprintf("face comparison error: %v", err))
\t}
\tresult.FaceMatch = comparison.Matched && comparison.Similarity >= u.cfg.SimilarityThreshold
\tresult.Similarity = comparison.Similarity
\tif !result.FaceMatch {
\t\treturn u.fail(ctx, cmd, result, "face mismatch")
\t}

\t// Step 5 -- Age computation
\tage := ageAt(identity.DateOfBirth, time.Now().UTC())
\tresult.AgeConfirmed = age >= u.cfg.MinAge
\tif !result.AgeConfirmed {
\t\treturn u.fail(ctx, cmd, result, "person is under minimum age")
\t}

\t// All stages passed.
\trecord := domain.NewAuditRecord(cmd.UserID, cmd.RequestID, result)
\tif saveErr := u.audit.Save(ctx, record); saveErr != nil {
\t\treturn VerifyAgeResponse{
\t\t\tAuditID:       record.ID.String(),
\t\t\tPassed:        true,
\t\t\tAgeConfirmed:  true,
\t\t\tFaceMatch:     true,
\t\t\tSimilarity:    result.Similarity,
\t\t\tLivenessScore: result.LivenessScore,
\t\t\tFailureReason: fmt.Sprintf("audit save failed: %v", saveErr),
\t\t}, nil
\t}

\treturn VerifyAgeResponse{
\t\tAuditID:       record.ID.String(),
\t\tPassed:        true,
\t\tAgeConfirmed:  true,
\t\tFaceMatch:     true,
\t\tSimilarity:    result.Similarity,
\t\tLivenessScore: result.LivenessScore,
\t}, nil
}

func (u *VerifyAgeUseCase) fail(
\tctx context.Context,
\tcmd VerifyAgeCommand,
\tresult domain.VerificationResult,
\treason string,
) (VerifyAgeResponse, error) {
\tresult.FailureReason = reason
\trecord := domain.NewAuditRecord(cmd.UserID, cmd.RequestID, result)
\t_ = u.audit.Save(ctx, record)
\treturn VerifyAgeResponse{
\t\tAuditID:       record.ID.String(),
\t\tPassed:        false,
\t\tAgeConfirmed:  result.AgeConfirmed,
\t\tFaceMatch:     result.FaceMatch,
\t\tSimilarity:    result.Similarity,
\t\tLivenessScore: result.LivenessScore,
\t\tFailureReason: reason,
\t}, nil
}

// ageAt computes the number of full years between dob and now.
func ageAt(dob, now time.Time) int {
\tyears := now.Year() - dob.Year()
\tif now.Month() < dob.Month() ||
\t\t(now.Month() == dob.Month() && now.Day() < dob.Day()) {
\t\tyears--
\t}
\treturn years
}
""")

# ============================================================
# internal/application/verification/verify_age_test.go
# ============================================================
write("internal/application/verification/verify_age_test.go", """\
package verification

import (
\t"context"
\t"testing"
\t"time"

\tdomain "github.com/psavelis/digital-eca/internal/domain/verification"
)

type mockCPF struct{ valid bool }

func (m *mockCPF) Validate(_ string) bool { return m.valid }

type mockLiveness struct {
\tsessionID string
\tresult    domain.LivenessSessionResult
\terr       error
}

func (m *mockLiveness) CreateSession(_ context.Context) (string, error) {
\treturn m.sessionID, m.err
}

func (m *mockLiveness) GetSessionResult(_ context.Context, _ string) (domain.LivenessSessionResult, error) {
\treturn m.result, m.err
}

type mockDOB struct {
\tidentity domain.ExtractedIdentity
\terr      error
}

func (m *mockDOB) ExtractDOB(_ context.Context, _ []byte) (domain.ExtractedIdentity, error) {
\treturn m.identity, m.err
}

type mockFaces struct {
\tcomparison domain.FaceComparison
\terr        error
}

func (m *mockFaces) CompareFaces(_ context.Context, _, _ []byte) (domain.FaceComparison, error) {
\treturn m.comparison, m.err
}

type mockAudit struct{ saved []domain.AuditRecord }

func (m *mockAudit) Save(_ context.Context, r domain.AuditRecord) error {
\tm.saved = append(m.saved, r)
\treturn nil
}

var defaultCfg = Config{
\tSimilarityThreshold: 90,
\tLivenessThreshold:   90,
\tMinAge:              18,
}

func dob18() time.Time {
\tnow := time.Now().UTC()
\treturn time.Date(now.Year()-18, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func dob17() time.Time {
\tnow := time.Now().UTC()
\treturn time.Date(now.Year()-17, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func happyCmd() VerifyAgeCommand {
\treturn VerifyAgeCommand{
\t\tRequestID:         "req-1",
\t\tUserID:            "user-abc",
\t\tCPF:               "11144477735",
\t\tLivenessSessionID: "session-1",
\t\tDocumentImage:     []byte("fake-image"),
\t}
}

func happyLiveness() domain.LivenessSessionResult {
\treturn domain.LivenessSessionResult{
\t\tSessionID:      "session-1",
\t\tConfidence:     95,
\t\tIsLive:         true,
\t\tReferenceImage: []byte("selfie"),
\t}
}

func TestVerifyAge_HappyPath(t *testing.T) {
\taudit := &mockAudit{}
\tuc := NewVerifyAgeUseCase(
\t\t&mockCPF{valid: true},
\t\t&mockLiveness{result: happyLiveness()},
\t\t&mockDOB{identity: domain.ExtractedIdentity{DateOfBirth: dob18(), Extracted: true}},
\t\t&mockFaces{comparison: domain.FaceComparison{Matched: true, Similarity: 95}},
\t\taudit,
\t\tdefaultCfg,
\t)
\tresp, err := uc.Execute(context.Background(), happyCmd())
\tif err != nil {
\t\tt.Fatalf("unexpected error: %v", err)
\t}
\tif !resp.Passed {
\t\tt.Errorf("expected Passed=true, got FailureReason=%q", resp.FailureReason)
\t}
\tif len(audit.saved) != 1 {
\t\tt.Errorf("expected 1 audit record, got %d", len(audit.saved))
\t}
}

func TestVerifyAge_InvalidCPF(t *testing.T) {
\tuc := NewVerifyAgeUseCase(&mockCPF{valid: false}, &mockLiveness{}, &mockDOB{}, &mockFaces{}, &mockAudit{}, defaultCfg)
\tresp, err := uc.Execute(context.Background(), happyCmd())
\tif err != nil {
\t\tt.Fatalf("unexpected error: %v", err)
\t}
\tif resp.Passed {
\t\tt.Error("expected Passed=false for invalid CPF")
\t}
}

func TestVerifyAge_LivenessFailure(t *testing.T) {
\tliveness := happyLiveness()
\tliveness.Confidence = 50
\tliveness.IsLive = false
\tuc := NewVerifyAgeUseCase(&mockCPF{valid: true}, &mockLiveness{result: liveness}, &mockDOB{}, &mockFaces{}, &mockAudit{}, defaultCfg)
\tresp, err := uc.Execute(context.Background(), happyCmd())
\tif err != nil {
\t\tt.Fatalf("unexpected error: %v", err)
\t}
\tif resp.Passed {
\t\tt.Error("expected Passed=false when liveness fails")
\t}
}

func TestVerifyAge_DOBNotExtracted(t *testing.T) {
\tuc := NewVerifyAgeUseCase(
\t\t&mockCPF{valid: true},
\t\t&mockLiveness{result: happyLiveness()},
\t\t&mockDOB{identity: domain.ExtractedIdentity{Extracted: false}},
\t\t&mockFaces{},
\t\t&mockAudit{},
\t\tdefaultCfg,
\t)
\tresp, err := uc.Execute(context.Background(), happyCmd())
\tif err != nil {
\t\tt.Fatalf("unexpected error: %v", err)
\t}
\tif resp.Passed {
\t\tt.Error("expected Passed=false when DOB is not extracted")
\t}
}

func TestVerifyAge_FaceMismatch(t *testing.T) {
\tuc := NewVerifyAgeUseCase(
\t\t&mockCPF{valid: true},
\t\t&mockLiveness{result: happyLiveness()},
\t\t&mockDOB{identity: domain.ExtractedIdentity{DateOfBirth: dob18(), Extracted: true}},
\t\t&mockFaces{comparison: domain.FaceComparison{Matched: false, Similarity: 60}},
\t\t&mockAudit{},
\t\tdefaultCfg,
\t)
\tresp, err := uc.Execute(context.Background(), happyCmd())
\tif err != nil {
\t\tt.Fatalf("unexpected error: %v", err)
\t}
\tif resp.Passed {
\t\tt.Error("expected Passed=false on face mismatch")
\t}
}

func TestVerifyAge_Underage(t *testing.T) {
\tuc := NewVerifyAgeUseCase(
\t\t&mockCPF{valid: true},
\t\t&mockLiveness{result: happyLiveness()},
\t\t&mockDOB{identity: domain.ExtractedIdentity{DateOfBirth: dob17(), Extracted: true}},
\t\t&mockFaces{comparison: domain.FaceComparison{Matched: true, Similarity: 95}},
\t\t&mockAudit{},
\t\tdefaultCfg,
\t)
\tresp, err := uc.Execute(context.Background(), happyCmd())
\tif err != nil {
\t\tt.Fatalf("unexpected error: %v", err)
\t}
\tif resp.Passed {
\t\tt.Error("expected Passed=false for underage person")
\t}
\tif resp.AgeConfirmed {
\t\tt.Error("expected AgeConfirmed=false for underage person")
\t}
}

func TestAgeAt(t *testing.T) {
\tcases := []struct {
\t\tdob      time.Time
\t\tnow      time.Time
\t\texpected int
\t}{
\t\t{time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), 25},
\t\t{time.Date(2007, 3, 21, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 21, 0, 0, 0, 0, time.UTC), 19},
\t\t{time.Date(2008, 3, 22, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 21, 0, 0, 0, 0, time.UTC), 17},
\t}
\tfor _, tc := range cases {
\t\tgot := ageAt(tc.dob, tc.now)
\t\tif got != tc.expected {
\t\t\tt.Errorf("ageAt(%v, %v) = %d, want %d", tc.dob, tc.now, got, tc.expected)
\t\t}
\t}
}
""")

# ============================================================
# internal/infrastructure/aws/rekognition/face_comparator.go
# ============================================================
write("internal/infrastructure/aws/rekognition/face_comparator.go", """\
// Package rekognition provides AWS Rekognition adapters.
package rekognition

import (
\t"context"
\t"fmt"

\t"github.com/aws/aws-sdk-go-v2/aws"
\t"github.com/aws/aws-sdk-go-v2/service/rekognition"
\t"github.com/aws/aws-sdk-go-v2/service/rekognition/types"

\tdomain "github.com/psavelis/digital-eca/internal/domain/verification"
)

// FaceComparatorAdapter implements the domain.FaceComparator port.
// The AWS client is created once at startup and injected here.
type FaceComparatorAdapter struct {
\tclient    *rekognition.Client
\tthreshold float32
}

// NewFaceComparatorAdapter constructs the adapter.
func NewFaceComparatorAdapter(client *rekognition.Client, similarityThreshold float32) *FaceComparatorAdapter {
\treturn &FaceComparatorAdapter{client: client, threshold: similarityThreshold}
}

// CompareFaces calls Rekognition CompareFaces.
// sourceImage is the selfie; targetImage is the ID document scan.
func (a *FaceComparatorAdapter) CompareFaces(
\tctx context.Context,
\tsourceImage, targetImage []byte,
) (domain.FaceComparison, error) {
\tthreshold := a.threshold
\tinput := &rekognition.CompareFacesInput{
\t\tSourceImage:         &types.Image{Bytes: sourceImage},
\t\tTargetImage:         &types.Image{Bytes: targetImage},
\t\tSimilarityThreshold: &threshold,
\t}

\toutput, err := a.client.CompareFaces(ctx, input)
\tif err != nil {
\t\treturn domain.FaceComparison{}, fmt.Errorf("rekognition CompareFaces: %w", err)
\t}
\tif len(output.FaceMatches) == 0 {
\t\treturn domain.FaceComparison{Matched: false, Similarity: 0}, nil
\t}
\tsimilarity := aws.ToFloat32(output.FaceMatches[0].Similarity)
\treturn domain.FaceComparison{
\t\tMatched:    similarity >= a.threshold,
\t\tSimilarity: similarity,
\t}, nil
}
""")

# ============================================================
# internal/infrastructure/aws/rekognition/liveness.go
# ============================================================
write("internal/infrastructure/aws/rekognition/liveness.go", """\
package rekognition

import (
\t"context"
\t"fmt"

\t"github.com/aws/aws-sdk-go-v2/aws"
\t"github.com/aws/aws-sdk-go-v2/service/rekognition"

\tdomain "github.com/psavelis/digital-eca/internal/domain/verification"
)

// LivenessAdapter implements the domain.LivenessDetector port.
// Two-step flow:
//  1. Server calls CreateSession -> returns sessionID
//  2. Browser SDK completes the challenge
//  3. Server calls GetSessionResult with the sessionID
type LivenessAdapter struct {
\tclient            *rekognition.Client
\tlivenessThreshold float32
}

// NewLivenessAdapter constructs the adapter.
func NewLivenessAdapter(client *rekognition.Client, livenessThreshold float32) *LivenessAdapter {
\treturn &LivenessAdapter{client: client, livenessThreshold: livenessThreshold}
}

// CreateSession creates a Rekognition Face Liveness session.
func (a *LivenessAdapter) CreateSession(ctx context.Context) (string, error) {
\toutput, err := a.client.CreateFaceLivenessSession(ctx, &rekognition.CreateFaceLivenessSessionInput{})
\tif err != nil {
\t\treturn "", fmt.Errorf("rekognition CreateFaceLivenessSession: %w", err)
\t}
\tif output.SessionId == nil {
\t\treturn "", fmt.Errorf("rekognition CreateFaceLivenessSession: empty session ID")
\t}
\treturn *output.SessionId, nil
}

// GetSessionResult fetches the result of a completed liveness challenge.
// The returned ReferenceImage must be used once and then discarded.
func (a *LivenessAdapter) GetSessionResult(
\tctx context.Context,
\tsessionID string,
) (domain.LivenessSessionResult, error) {
\toutput, err := a.client.GetFaceLivenessSessionResults(ctx, &rekognition.GetFaceLivenessSessionResultsInput{
\t\tSessionId: aws.String(sessionID),
\t})
\tif err != nil {
\t\treturn domain.LivenessSessionResult{}, fmt.Errorf("rekognition GetFaceLivenessSessionResults: %w", err)
\t}

\tconfidence := aws.ToFloat32(output.Confidence)
\tresult := domain.LivenessSessionResult{
\t\tSessionID:  sessionID,
\t\tConfidence: confidence,
\t\tIsLive:     confidence >= a.livenessThreshold,
\t}

\tif output.ReferenceImage != nil && output.ReferenceImage.Bytes != nil {
\t\timg := make([]byte, len(output.ReferenceImage.Bytes))
\t\tcopy(img, output.ReferenceImage.Bytes)
\t\tresult.ReferenceImage = img
\t}

\treturn result, nil
}
""")

# ============================================================
# internal/infrastructure/aws/textract/dob_extractor.go
# ============================================================
write("internal/infrastructure/aws/textract/dob_extractor.go", """\
// Package textract provides an AWS Textract AnalyzeID adapter.
package textract

import (
\t"context"
\t"fmt"
\t"strings"
\t"time"

\t"github.com/aws/aws-sdk-go-v2/aws"
\t"github.com/aws/aws-sdk-go-v2/service/textract"
\t"github.com/aws/aws-sdk-go-v2/service/textract/types"

\tdomain "github.com/psavelis/digital-eca/internal/domain/verification"
)

// dateFormats lists date layouts that Textract returns for Brazilian docs.
var dateFormats = []string{
\t"02/01/2006",
\t"2006-01-02",
\t"02-01-2006",
\t"01/02/2006",
\t"02/01/06",
}

// DOBExtractorAdapter implements domain.DOBExtractor via Textract AnalyzeID.
type DOBExtractorAdapter struct {
\tclient *textract.Client
}

// NewDOBExtractorAdapter constructs the adapter.
func NewDOBExtractorAdapter(client *textract.Client) *DOBExtractorAdapter {
\treturn &DOBExtractorAdapter{client: client}
}

// ExtractDOB calls Textract AnalyzeID and returns the DATE_OF_BIRTH field.
// All raw document text is discarded after the call.
func (a *DOBExtractorAdapter) ExtractDOB(
\tctx context.Context,
\tdocumentImage []byte,
) (domain.ExtractedIdentity, error) {
\tinput := &textract.AnalyzeIDInput{
\t\tDocumentPages: []types.Document{
\t\t\t{Bytes: documentImage},
\t\t},
\t}

\toutput, err := a.client.AnalyzeID(ctx, input)
\tif err != nil {
\t\treturn domain.ExtractedIdentity{}, fmt.Errorf("textract AnalyzeID: %w", err)
\t}

\tfor _, doc := range output.IdentityDocuments {
\t\tfor _, field := range doc.IdentityDocumentFields {
\t\t\tif field.Type == nil || field.ValueDetection == nil {
\t\t\t\tcontinue
\t\t\t}
\t\t\tif aws.ToString(field.Type.Text) != "DATE_OF_BIRTH" {
\t\t\t\tcontinue
\t\t\t}
\t\t\traw := strings.TrimSpace(aws.ToString(field.ValueDetection.Text))
\t\t\tdob, parsed := parseDOB(raw)
\t\t\tif !parsed {
\t\t\t\treturn domain.ExtractedIdentity{Extracted: false}, nil
\t\t\t}
\t\t\treturn domain.ExtractedIdentity{DateOfBirth: dob, Extracted: true}, nil
\t\t}
\t}
\treturn domain.ExtractedIdentity{Extracted: false}, nil
}

func parseDOB(s string) (time.Time, bool) {
\tfor _, layout := range dateFormats {
\t\tt, err := time.Parse(layout, s)
\t\tif err == nil {
\t\t\treturn t.UTC(), true
\t\t}
\t}
\treturn time.Time{}, false
}
""")

# ============================================================
# internal/infrastructure/postgres/audit_repository.go
# ============================================================
write("internal/infrastructure/postgres/audit_repository.go", """\
// Package postgres provides the PostgreSQL AuditRepository adapter.
package postgres

import (
\t"context"
\t"fmt"

\t"github.com/jackc/pgx/v5/pgxpool"

\tdomain "github.com/psavelis/digital-eca/internal/domain/verification"
)

const insertAuditRecord = `
INSERT INTO audit_records (
\tid, user_id, request_id, verified_at,
\tcpf_valid, liveness_pass, liveness_score,
\tdob_extracted, face_match, similarity,
\tage_confirmed, passed, failure_reason
) VALUES (
\t$1, $2, $3, $4,
\t$5, $6, $7,
\t$8, $9, $10,
\t$11, $12, $13
)`

// AuditRepository persists AuditRecord entities (no PII).
type AuditRepository struct {
\tpool *pgxpool.Pool
}

// NewAuditRepository constructs the repository.
func NewAuditRepository(pool *pgxpool.Pool) *AuditRepository {
\treturn &AuditRepository{pool: pool}
}

// Save inserts a single AuditRecord.
func (r *AuditRepository) Save(ctx context.Context, rec domain.AuditRecord) error {
\t_, err := r.pool.Exec(ctx, insertAuditRecord,
\t\trec.ID,
\t\trec.UserID,
\t\trec.RequestID,
\t\trec.VerifiedAt,
\t\trec.Result.CPFValid,
\t\trec.Result.LivenessPass,
\t\trec.Result.LivenessScore,
\t\trec.Result.DOBExtracted,
\t\trec.Result.FaceMatch,
\t\trec.Result.Similarity,
\t\trec.Result.AgeConfirmed,
\t\trec.Result.Passed(),
\t\trec.Result.FailureReason,
\t)
\tif err != nil {
\t\treturn fmt.Errorf("postgres AuditRepository.Save: %w", err)
\t}
\treturn nil
}
""")

# ============================================================
# internal/infrastructure/http/gin/middleware/middleware.go
# ============================================================
write("internal/infrastructure/http/gin/middleware/middleware.go", """\
// Package middleware provides Gin HTTP middleware.
package middleware

import (
\t"net/http"
\t"sync"

\t"github.com/gin-gonic/gin"
\t"github.com/google/uuid"
\t"golang.org/x/time/rate"
)

const requestIDHeader = "X-Request-ID"

// RequestID injects a unique correlation ID into every request.
func RequestID() gin.HandlerFunc {
\treturn func(c *gin.Context) {
\t\tid := c.GetHeader(requestIDHeader)
\t\tif id == "" {
\t\t\tid = uuid.New().String()
\t\t}
\t\tc.Set(requestIDHeader, id)
\t\tc.Header(requestIDHeader, id)
\t\tc.Next()
\t}
}

// GetRequestID retrieves the correlation ID set by RequestID middleware.
func GetRequestID(c *gin.Context) string {
\tv, _ := c.Get(requestIDHeader)
\tid, _ := v.(string)
\treturn id
}

type ipLimiter struct {
\tmu       sync.Mutex
\tlimiters map[string]*rate.Limiter
\tr        rate.Limit
\tburst    int
}

func newIPLimiter(r rate.Limit, burst int) *ipLimiter {
\treturn &ipLimiter{limiters: make(map[string]*rate.Limiter), r: r, burst: burst}
}

func (il *ipLimiter) get(ip string) *rate.Limiter {
\til.mu.Lock()
\tdefer il.mu.Unlock()
\tl, ok := il.limiters[ip]
\tif !ok {
\t\tl = rate.NewLimiter(il.r, il.burst)
\t\til.limiters[ip] = l
\t}
\treturn l
}

// RateLimit enforces a per-IP token-bucket rate limit.
// Requests that exceed the limit receive HTTP 429.
func RateLimit(rps float64, burst int) gin.HandlerFunc {
\tlimiter := newIPLimiter(rate.Limit(rps), burst)
\treturn func(c *gin.Context) {
\t\tif !limiter.get(c.ClientIP()).Allow() {
\t\t\tc.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
\t\t\t\t"error": "rate limit exceeded -- please try again later",
\t\t\t})
\t\t\treturn
\t\t}
\t\tc.Next()
\t}
}
""")

# ============================================================
# internal/infrastructure/http/gin/handler_session.go
# ============================================================
write("internal/infrastructure/http/gin/handler_session.go", """\
package gin

import (
\t"net/http"

\t"github.com/gin-gonic/gin"

\tappverification "github.com/psavelis/digital-eca/internal/application/verification"
\t"github.com/psavelis/digital-eca/internal/infrastructure/http/gin/middleware"
)

type sessionHandler struct {
\tuc *appverification.VerifyAgeUseCase
}

func newSessionHandler(uc *appverification.VerifyAgeUseCase) *sessionHandler {
\treturn &sessionHandler{uc: uc}
}

func (h *sessionHandler) handle(c *gin.Context) {
\tcmd := appverification.InitSessionCommand{
\t\tRequestID: middleware.GetRequestID(c),
\t}
\tresp, err := h.uc.InitSession(c.Request.Context(), cmd)
\tif err != nil {
\t\tc.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create liveness session"})
\t\treturn
\t}
\tc.JSON(http.StatusCreated, resp)
}
""")

# ============================================================
# internal/infrastructure/http/gin/handler_verify.go
# ============================================================
write("internal/infrastructure/http/gin/handler_verify.go", """\
package gin

import (
\t"io"
\t"net/http"
\t"strings"

\t"github.com/gin-gonic/gin"

\tappverification "github.com/psavelis/digital-eca/internal/application/verification"
\t"github.com/psavelis/digital-eca/internal/infrastructure/http/gin/middleware"
)

const maxDocumentSizeBytes = 5 * 1024 * 1024 // 5 MB

var allowedMIMETypes = map[string]bool{
\t"image/jpeg": true,
\t"image/png":  true,
}

type verifyHandler struct {
\tuc *appverification.VerifyAgeUseCase
}

func newVerifyHandler(uc *appverification.VerifyAgeUseCase) *verifyHandler {
\treturn &verifyHandler{uc: uc}
}

func (h *verifyHandler) handle(c *gin.Context) {
\tif err := c.Request.ParseMultipartForm(maxDocumentSizeBytes); err != nil {
\t\tc.JSON(http.StatusBadRequest, gin.H{"error": "request body too large or malformed"})
\t\treturn
\t}

\tsessionID := strings.TrimSpace(c.PostForm("session_id"))
\tuserID := strings.TrimSpace(c.PostForm("user_id"))
\tcpf := strings.TrimSpace(c.PostForm("cpf"))

\tif sessionID == "" || userID == "" || cpf == "" {
\t\tc.JSON(http.StatusBadRequest, gin.H{"error": "session_id, user_id, and cpf are required"})
\t\treturn
\t}

\tfileHeader, err := c.FormFile("id_document")
\tif err != nil {
\t\tc.JSON(http.StatusBadRequest, gin.H{"error": "id_document field is required"})
\t\treturn
\t}
\tif fileHeader.Size > maxDocumentSizeBytes {
\t\tc.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "id_document exceeds the 5 MB size limit"})
\t\treturn
\t}

\tfile, err := fileHeader.Open()
\tif err != nil {
\t\tc.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open uploaded file"})
\t\treturn
\t}
\tdefer file.Close()

\t// Read into memory only; never written to disk or persistent store (LGPD Art. 46).
\tdocBytes, err := io.ReadAll(io.LimitReader(file, maxDocumentSizeBytes))
\tif err != nil {
\t\tc.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read uploaded file"})
\t\treturn
\t}

\t// Validate MIME type from content (not trusted header/extension).
\tdetectedMIME := http.DetectContentType(docBytes)
\tif !allowedMIMETypes[detectedMIME] {
\t\tc.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "id_document must be a JPEG or PNG image"})
\t\treturn
\t}

\tcmd := appverification.VerifyAgeCommand{
\t\tRequestID:         middleware.GetRequestID(c),
\t\tUserID:            userID,
\t\tCPF:               cpf,
\t\tLivenessSessionID: sessionID,
\t\tDocumentImage:     docBytes,
\t}

\tresp, err := h.uc.Execute(c.Request.Context(), cmd)
\tif err != nil {
\t\tc.JSON(http.StatusInternalServerError, gin.H{"error": "verification pipeline error"})
\t\treturn
\t}

\tstatus := http.StatusOK
\tif !resp.Passed {
\t\tstatus = http.StatusForbidden
\t}
\tc.JSON(status, resp)
}
""")

# ============================================================
# internal/infrastructure/http/gin/router.go
# ============================================================
write("internal/infrastructure/http/gin/router.go", """\
// Package gin wires all HTTP routes and middleware for the Digital ECA API.
package gin

import (
\t"embed"
\t"net/http"

\t"github.com/gin-gonic/gin"

\tappverification "github.com/psavelis/digital-eca/internal/application/verification"
\t"github.com/psavelis/digital-eca/internal/infrastructure/http/gin/middleware"
)

// NewRouter constructs and returns a configured *gin.Engine.
func NewRouter(uc *appverification.VerifyAgeUseCase, webFS embed.FS, rps float64, burst int) *gin.Engine {
\tr := gin.New()
\tr.Use(gin.Recovery())
\tr.Use(middleware.RequestID())
\tr.Use(middleware.RateLimit(rps, burst))

\tr.GET("/", func(c *gin.Context) {
\t\tdata, err := webFS.ReadFile("web/index.html")
\t\tif err != nil {
\t\t\tc.Status(http.StatusInternalServerError)
\t\t\treturn
\t\t}
\t\tc.Data(http.StatusOK, "text/html; charset=utf-8", data)
\t})

\tr.GET("/health", func(c *gin.Context) {
\t\tc.JSON(http.StatusOK, gin.H{"status": "ok"})
\t})

\tv1 := r.Group("/v1/verify")
\t{
\t\tsh := newSessionHandler(uc)
\t\tv1.POST("/session", sh.handle)

\t\tvh := newVerifyHandler(uc)
\t\tv1.POST("/document", vh.handle)
\t}

\treturn r
}
""")

print("\\nAll files rewritten successfully.")
