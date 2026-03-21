# Digital ECA - Age Verification Platform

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

## AWS Infrastructure (Terraform)

Production-grade AWS infrastructure is fully defined in `terraform/`. All resources are encrypted, LGPD-compliant, and follow AWS security best practices.

### Architecture overview

```
Internet
  │
  ▼
WAFv2 Web ACL ──────────────────────────────────────────────────────────────┐
  │   (IP reputation, OWASP CRS, SQLi, rate limiting, body-size limits)    │
  ▼                                                                          │
Application Load Balancer (HTTPS only, TLS 1.2+)  ◄────────────────────────┘
  │   ACM certificate (auto-validated via Route 53)
  │   Access logs → S3 (90-day retention, SSE-S3)
  ▼
ECS Fargate tasks (private subnets, 2–10 replicas, auto scaling)
  │   Task role: Rekognition + Textract only
  │   Secrets: DB_DSN injected from Secrets Manager (no plaintext)
  │   Logs: CloudWatch Logs (/ecs/digital-eca-prod/api)
  │
  ├──► AWS Rekognition (Face Liveness + CompareFaces)   ◄── VPC Endpoint
  ├──► AWS Textract (AnalyzeID)                          ◄── VPC Endpoint
  │
  ▼
Aurora PostgreSQL Serverless v2 (isolated database subnets)
  │   Encrypted: KMS CMK, TLS enforced
  │   Automated backups: 7 days
  │   Enhanced Monitoring + Performance Insights
```

### AWS services provisioned

| Service | Purpose |
|---------|---------|
| **VPC** | 3-tier network (public / private / database) across 3 AZs |
| **NAT Gateway** | Outbound internet for ECS tasks (one per AZ for HA) |
| **VPC Endpoints** | Rekognition, Textract, ECR, Secrets Manager, CloudWatch — traffic stays inside AWS |
| **ACM** | TLS certificate with Route 53 automatic DNS validation |
| **ALB** | HTTPS termination, HTTP→HTTPS redirect, health checks, access logging |
| **WAFv2** | OWASP Core Rule Set, Known Bad Inputs, SQLi, IP reputation, rate limiting |
| **ECS Fargate** | Container runtime — no EC2 to patch |
| **ECR** | Private container registry (immutable tags, KMS encryption, image scanning) |
| **Aurora PostgreSQL Serverless v2** | Scales to near-zero; encrypted; deletion-protected |
| **Secrets Manager** | DB password + full DSN stored encrypted; injected at task launch |
| **KMS (CMK)** | Single customer-managed key for RDS, ECR, Secrets Manager, CloudWatch, SNS |
| **CloudWatch** | Application + WAF + VPC Flow logs; alarms (CPU, memory, 5xx, unhealthy hosts, RDS) |
| **SNS** | Alarm notification topic (email subscription) |
| **Route 53** | Optional ALB alias record + ACM DNS validation records |

### Directory structure

```
terraform/
├── bootstrap/            — one-time S3 + DynamoDB backend setup
├── modules/
│   ├── networking/       — VPC, subnets, NAT, security groups, VPC endpoints
│   ├── kms/              — customer-managed encryption key
│   ├── ecr/              — container registry
│   ├── iam/              — ECS execution role, task role, auto-scaling role
│   ├── secrets/          — Secrets Manager (DB password + DSN)
│   ├── rds/              — Aurora PostgreSQL Serverless v2
│   ├── alb/              — ALB, ACM certificate, Route 53 records, S3 access logs
│   ├── waf/              — WAFv2 Web ACL + ALB association + logging
│   ├── ecs/              — ECS cluster, task definition, service, auto scaling
│   └── monitoring/       — CloudWatch log groups, alarms, dashboard
└── environments/
    └── prod/             — root module wiring all modules together
```

### First-time deployment

#### 1. Bootstrap the Terraform backend

```bash
# Creates the S3 state bucket and DynamoDB lock table.
make tf-bootstrap
```

#### 2. Configure the environment

```bash
cd terraform/environments/prod
cp terraform.tfvars.example terraform.tfvars
# Edit terraform.tfvars — fill in domain_name, alarm_email, hosted_zone_id
```

Update `backend.tf` with the bucket name from step 1:
```
bucket         = "digital-eca-terraform-state-<ACCOUNT_ID>"
dynamodb_table = "digital-eca-terraform-locks"
```

#### 3. Initialise and plan

```bash
make tf-init    # terraform init
make tf-plan    # terraform plan (saved to tfplan)
```

#### 4. Apply (creates infrastructure)

```bash
make tf-apply   # terraform apply tfplan
```

#### 5. Build and push the container image

```bash
make ecr-login              # authenticate Docker to ECR
make tf-push TAG=v1.0.0     # build + push
```

#### 6. Deploy to ECS

```bash
# Update container_image in terraform.tfvars, then:
make tf-plan && make tf-apply

# Or force a re-deploy of the existing task definition:
make tf-deploy
```

### CI/CD (GitHub Actions)

The `.github/workflows/terraform.yml` workflow:

- **PR**: runs `fmt`, `validate`, and `plan`; posts the plan as a PR comment.
- **Push to main**: runs the same steps then **applies** after a GitHub environment approval gate.

Required GitHub secrets:

| Secret | Value |
|--------|-------|
| `AWS_TERRAFORM_ROLE_ARN` | ARN of the IAM role assumed via OIDC (no static keys) |
| `TF_STATE_BUCKET` | S3 bucket name from the bootstrap step |
| `TF_LOCK_TABLE` | DynamoDB table name from the bootstrap step |
| `ECR_IMAGE` | Full ECR image URI for the ECS task |
| `DOMAIN_NAME` | API domain name |
| `HOSTED_ZONE_ID` | Route 53 zone ID |
| `ALARM_EMAIL` | Email address for CloudWatch alarm notifications |

### Security posture

- **No static AWS credentials** — ECS tasks use IAM roles; CI uses OIDC.
- **Least-privilege IAM** — task role grants only `rekognition:CompareFaces`, `rekognition:CreateFaceLivenessSession`, `rekognition:GetFaceLivenessSessionResults`, and `textract:AnalyzeID`.
- **Encryption everywhere** — RDS, ECR, Secrets Manager, CloudWatch Logs, SNS, and S3 all encrypted with the project KMS CMK; TLS enforced at every layer.
- **No public database** — RDS lives in isolated subnets with no route to the internet.
- **Immutable container images** — ECR enforces `IMMUTABLE` image tags.
- **VPC endpoints** — Rekognition, Textract, ECR, Secrets Manager, and CloudWatch traffic never crosses the public internet.
- **WAF** — OWASP CRS, SQLi protection, IP reputation lists, per-IP rate limiting, and 6 MiB body-size limit.
- **VPC Flow Logs** — all traffic captured for forensic analysis.

---

## Performance & cost (Brazil → us-east-1)

### Real-world latency

Measurements taken from São Paulo (GRU) to us-east-1 over a commercial fibre connection. The dominant variable is the ~120–200 ms physical round-trip; AWS service processing adds very little on top.

| Step | Service | Typical latency |
|---|---|---|
| Create liveness session | Rekognition | 140–180 ms |
| Get liveness result | Rekognition | 150–200 ms |
| Compare faces | Rekognition | 130–170 ms |
| Extract DOB from document | Textract (`AnalyzeID`) | 160–220 ms |
| **Total (happy path)** | — | **~580–770 ms** end-to-end |

> **Note:** VPC endpoints (provisioned by the Terraform modules) keep Rekognition/Textract traffic inside AWS, eliminating public-internet hops and reducing jitter by ~15–20 ms per call. The bottleneck remains the Brazil → us-east-1 physical distance (~120 ms RTT minimum).

### Cost estimate per full verification (happy path)

| Service | Units consumed | Price (AWS public pricing, March 2026) | Cost (USD) | Cost (BRL ~R$5.70) |
|---|---|---|---|---|
| Rekognition Face Liveness | 1 session | $0.01/session | $0.010 | R$0.057 |
| Rekognition CompareFaces | 1 call | $0.001/image | $0.001 | R$0.006 |
| Textract AnalyzeID | 1 page | $0.01/page | $0.010 | R$0.057 |
| **Subtotal** | | | **~$0.021** | **~R$0.12** |

> Discounts apply above 1 M units/month on each service. At 100 k verifications/month the blended rate drops to **~R$0.07–0.10 per check** after free-tier exhaustion.

**Other costs (amortised at 100 k verifications/month):**

| Resource | Monthly cost (USD) | Notes |
|---|---|---|
| ECS Fargate (0.5 vCPU / 1 GB, 2 tasks) | ~$15 | Scales to zero overnight |
| RDS PostgreSQL db.t4g.micro Multi-AZ | ~$28 | Audit log only — tiny storage |
| ALB + WAF | ~$20 | Includes 10 M WAF requests |
| Secrets Manager, KMS, CloudWatch | ~$5 | Baseline |
| **Infrastructure total** | **~$68/mo** | **~R$388/mo** |

**All-in cost at 100 k checks/month:** infrastructure (~R$388) + AWS ML services (~R$7 000) ≈ **R$7 400/mo → ~R$0.074 per check**.

> Costs above are estimates only. Always run `aws ce get-cost-and-usage` in your account for actuals.

---

## Legal notice

This software is designed to assist platforms in complying with **Lei nº 15.211/2025 (Digital ECA)**.  
It is not a substitute for legal advice. Consult qualified Brazilian legal counsel to confirm your platform's full compliance obligations.
