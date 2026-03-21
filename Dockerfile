# ── Stage 1: Build ────────────────────────────────────────────────────────────
# Pin to same patch as go.mod `go` directive to guarantee reproducible builds.
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Copy dependency manifests first so that the layer is cached when only source
# code changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a statically linked binary. CGO is disabled to produce a self-contained
# executable compatible with a distroless base image.
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /out/api \
    ./cmd/api

# ── Stage 2: Runtime ──────────────────────────────────────────────────────────
# Use the Chainguard static image (distroless equivalent, no shell, no package
# manager) to minimise the attack surface.
FROM cgr.dev/chainguard/static:latest

# Non-root user provided by the static base image.
USER nonroot

COPY --from=builder /out/api /api

# Migrations are resolved relative to the working directory at runtime.
COPY --from=builder /src/internal/infrastructure/postgres/migrations \
     /internal/infrastructure/postgres/migrations

EXPOSE 8080

ENTRYPOINT ["/api"]
