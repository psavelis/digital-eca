# Digital ECA — Age Verification Platform

**Lei nº 15.211/2025 (Digital ECA)** compliance service in Go.  
In force since **March 17, 2026**. Self-declaration is explicitly prohibited (Art. 9 §1º).

---

## Verification pipeline

```
CPF checksum
  → Face Liveness (AWS Rekognition)
    → DOB extraction (AWS Textract AnalyzeID)
      → Face comparison selfie ↔ ID document (AWS Rekognition)
        → Age ≥ 18 check
          → Audit record (PostgreSQL, zero PII)
```

## Architecture

Hexagonal / Clean Architecture.  
All domain logic is in `internal/domain/verification/` with no infrastructure imports.  
All AWS and PostgreSQL code is in `internal/infrastructure/` and implements domain port interfaces.

```
cmd/api/               — main entrypoint + migrations runner
internal/
  domain/verification/ — entities, value objects, port interfaces
    cpf/               — pure-Go mod-11 CPF checksum validator
  application/verification/ — VerifyAgeUseCase (orchestrates pipeline)
  infrastructure/
    aws/rekognition/   — FaceComparator + LivenessDetector adapters
    aws/textract/      — DOBExtractor adapter (AnalyzeID)
    postgres/          — AuditRepository + SQL migrations
    http/gin/          — Gin router, handlers, middleware
web/index.html         — embedded single-page frontend
```

## Quickstart (local development)

### Prerequisites
- Go 1.22+
- Docker + Docker Compose
- AWS credentials with Rekognition and Textract access

### 1. Clone and configure

```bash
cp .env.example .env
# Edit .env with your AWS credentials and preferred thresholds
```

### 2. Start with Docker Compose

```bash
docker compose up --build
```

The API is available at `http://localhost:8080`.  
The verification UI is served at `http://localhost:8080/`.

> **Note** — AWS Rekognition Face Liveness requires HTTPS in production.
> For local testing, disable liveness in the UI and test the document/face
> comparison flow separately.

### 3. Run without Docker

```bash
# Start only Postgres
docker compose up -d postgres

# Populate .env then run
go run ./cmd/api
```

### 4. Run tests

```bash
# Unit tests (no AWS or Postgres required)
go test ./internal/...

# Just the CPF validator
go test ./internal/domain/verification/cpf/...

# Just the use-case tests (all ports mocked)
go test ./internal/application/verification/...
```

---

## API reference

### `POST /v1/verify/session`
Creates a Rekognition Face Liveness session.

**Response `201`**
```json
{ "session_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" }
```

Pass `session_id` to the [AWS Amplify Liveness SDK](https://ui.docs.amplify.aws/react/connected-components/liveness) in the browser.

---

### `POST /v1/verify/document`
Runs the full verification pipeline.

**Request** — `multipart/form-data`

| Field         | Type   | Description |
|---------------|--------|-------------|
| `session_id`  | string | ID from `/v1/verify/session` after the browser liveness challenge |
| `user_id`     | string | Opaque platform user identifier (never stored as PII) |
| `cpf`         | string | CPF with or without formatting |
| `id_document` | file   | JPEG or PNG scan of RG, CNH, or passport (max 5 MB) |

**Response `200`** — verification passed
```json
{
  "audit_id":       "uuid",
  "passed":         true,
  "age_confirmed":  true,
  "face_match":     true,
  "similarity":     95.4,
  "liveness_score": 98.1
}
```

**Response `403`** — verification failed
```json
{
  "audit_id":       "uuid",
  "passed":         false,
  "age_confirmed":  false,
  "face_match":     true,
  "similarity":     92.0,
  "liveness_score": 97.3,
  "failure_reason": "person is under minimum age"
}
```

---

## Environment variables

| Variable               | Default      | Description |
|------------------------|--------------|-------------|
| `PORT`                 | `8080`       | HTTP listen port |
| `AWS_REGION`           | `us-east-1`  | AWS region for Rekognition + Textract |
| `AWS_ACCESS_KEY_ID`    | —            | AWS access key (use IAM roles in production) |
| `AWS_SECRET_ACCESS_KEY`| —            | AWS secret key |
| `DB_DSN`               | **required** | PostgreSQL DSN (pgx/v5 format) |
| `SIMILARITY_THRESHOLD` | `90`         | Minimum face-similarity score (0–100) |
| `LIVENESS_THRESHOLD`   | `90`         | Minimum liveness-confidence score (0–100) |
| `MIN_AGE`              | `18`         | Minimum age in years (keep at 18 for ECA compliance) |
| `RATE_LIMIT_RPS`       | `5`          | Sustained requests per second per IP |
| `RATE_LIMIT_BURST`     | `10`         | Maximum burst per IP |

---

## LGPD / ECA data minimisation

- **Images are never persisted.** Document and selfie bytes are processed entirely in memory and discarded after every request (LGPD Art. 46, ECA Art. 13).
- **Audit records contain zero PII.** The `audit_records` table stores only: `user_id` (opaque), `timestamp`, pipeline outcome flags, and similarity scores.
- **CPF is never stored.** Only the boolean result of the checksum validation is used downstream.

---

## Required AWS IAM permissions

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "rekognition:CompareFaces",
        "rekognition:CreateFaceLivenessSession",
        "rekognition:GetFaceLivenessSessionResults"
      ],
      "Resource": "*"
    },
    {
      "Effect": "Allow",
      "Action": ["textract:AnalyzeID"],
      "Resource": "*"
    }
  ]
}
```

---

## Legal notice

This software is designed to assist platforms in complying with **Lei nº 15.211/2025 (Digital ECA)**.  
It is not a substitute for legal advice. Consult qualified Brazilian legal counsel to confirm your platform's full compliance obligations.
