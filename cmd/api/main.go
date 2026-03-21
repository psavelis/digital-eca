// Command api is the entrypoint for the Digital ECA age-verification service.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/rekognition"
	"github.com/aws/aws-sdk-go-v2/service/textract"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/psavelis/digital-eca/assets"
	appverification "github.com/psavelis/digital-eca/internal/application/verification"
	domain "github.com/psavelis/digital-eca/internal/domain/verification"
	"github.com/psavelis/digital-eca/internal/domain/verification/cpf"
	rekognitionadapter "github.com/psavelis/digital-eca/internal/infrastructure/aws/rekognition"
	textractadapter "github.com/psavelis/digital-eca/internal/infrastructure/aws/textract"
	ginrouter "github.com/psavelis/digital-eca/internal/infrastructure/http/gin"
	"github.com/psavelis/digital-eca/internal/infrastructure/mock"
	"github.com/psavelis/digital-eca/internal/infrastructure/postgres"
)

func main() {
	_ = godotenv.Load()
	cfg := mustLoadConfig()
	ctx := context.Background()

	var (
		livenessAdapter domain.LivenessDetector
		faceAdapter     domain.FaceComparator
		dobAdapter      domain.DOBExtractor
	)

	if cfg.mockAWS {
		log.Println("MOCK_AWS=true: using in-process stub adapters (no AWS credentials required)")
		livenessAdapter = mock.NewLivenessAdapter(cfg.livenessThreshold)
		faceAdapter = mock.NewFaceComparatorAdapter(cfg.similarityThreshold)
		dobAdapter = mock.NewDOBExtractorAdapter(cfg.mockDOB)
	} else {
		awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.awsRegion))
		if err != nil {
			log.Fatalf("failed to load AWS config: %v", err)
		}
		rekClient := rekognition.NewFromConfig(awsCfg)
		txtClient := textract.NewFromConfig(awsCfg)
		livenessAdapter = rekognitionadapter.NewLivenessAdapter(rekClient, cfg.livenessThreshold)
		faceAdapter = rekognitionadapter.NewFaceComparatorAdapter(rekClient, cfg.similarityThreshold)
		dobAdapter = textractadapter.NewDOBExtractorAdapter(txtClient)
	}

	pool, err := pgxpool.New(ctx, cfg.dbDSN)
	if err != nil {
		log.Fatalf("failed to create postgres pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("postgres ping failed: %v", err)
	}
	log.Println("postgres: connected")

	if err := runMigrations(cfg.dbDSN); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}
	auditRepo := postgres.NewAuditRepository(pool)
	cpfValidator := cpf.New()

	ucCfg := appverification.Config{
		SimilarityThreshold: cfg.similarityThreshold,
		LivenessThreshold:   cfg.livenessThreshold,
		MinAge:              cfg.minAge,
	}
	uc := appverification.NewVerifyAgeUseCase(
		cpfValidator,
		livenessAdapter,
		dobAdapter,
		faceAdapter,
		auditRepo,
		ucCfg,
	)

	router := ginrouter.NewRouter(uc, assets.FS, cfg.rateLimitRPS, cfg.rateLimitBurst)
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("server listening on :%s", cfg.port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down gracefully...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("server stopped")
}

type appConfig struct {
	port                string
	awsRegion           string
	dbDSN               string
	similarityThreshold float32
	livenessThreshold   float32
	minAge              int
	rateLimitRPS        float64
	rateLimitBurst      int
	// offline / development mode
	mockAWS bool
	mockDOB time.Time
}

func mustLoadConfig() appConfig {
	return appConfig{
		port:                envOr("PORT", "8080"),
		awsRegion:           envOr("AWS_REGION", "us-east-1"),
		dbDSN:               mustEnv("DB_DSN"),
		similarityThreshold: float32(mustFloat("SIMILARITY_THRESHOLD", 90.0)),
		livenessThreshold:   float32(mustFloat("LIVENESS_THRESHOLD", 90.0)),
		minAge:              mustInt("MIN_AGE", 18),
		rateLimitRPS:        mustFloat("RATE_LIMIT_RPS", 5.0),
		rateLimitBurst:      mustInt("RATE_LIMIT_BURST", 10),
		mockAWS:             os.Getenv("MOCK_AWS") == "true",
		mockDOB:             parseMockDOB(envOr("MOCK_DOB", "1990-06-15")),
	}
}

// parseMockDOB parses a YYYY-MM-DD date string; falls back to 1990-06-15 on error.
func parseMockDOB(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		log.Printf("warning: invalid MOCK_DOB %q, using 1990-06-15", s)
		t, _ = time.Parse("2006-01-02", "1990-06-15")
	}
	return t.UTC()
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("required environment variable %q is not set", key)
	}
	return v
}

func mustFloat(key string, fallback float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		log.Fatalf("invalid value for %q: %v", key, err)
	}
	return f
}

func mustInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		log.Fatalf("invalid value for %q: %v", key, err)
	}
	return i
}
