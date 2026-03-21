terraform {
  required_providers {
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }
}

# ── Secrets Manager: DB password (used by RDS at cluster creation) ─────────────
resource "aws_secretsmanager_secret" "db_password" {
  name                    = "${var.name_prefix}/rds/password"
  description             = "Aurora PostgreSQL master password for ${var.name_prefix}"
  kms_key_id              = var.kms_key_arn
  recovery_window_in_days = var.recovery_window_in_days

  tags = var.tags
}

resource "aws_secretsmanager_secret_version" "db_password" {
  secret_id     = aws_secretsmanager_secret.db_password.id
  secret_string = var.db_password

  # Never rotate the stored value from Terraform after the initial create.
  # Use AWS Secrets Manager rotation or an out-of-band process instead.
  lifecycle {
    ignore_changes = [secret_string]
  }
}

# ── Secrets Manager: Full DB DSN ──────────────────────────────────────────────
# Created after RDS is provisioned; the host is passed in by the root module.
resource "aws_secretsmanager_secret" "db_dsn" {
  name                    = "${var.name_prefix}/rds/dsn"
  description             = "Full PostgreSQL DSN (pgx/v5) for ${var.name_prefix}"
  kms_key_id              = var.kms_key_arn
  recovery_window_in_days = var.recovery_window_in_days

  tags = var.tags
}

resource "aws_secretsmanager_secret_version" "db_dsn" {
  secret_id = aws_secretsmanager_secret.db_dsn.id
  secret_string = format(
    "postgres://%s:%s@%s:5432/%s?sslmode=require",
    var.db_username,
    var.db_password,
    var.db_host,
    var.db_name,
  )

  lifecycle {
    ignore_changes = [secret_string]
  }
}
