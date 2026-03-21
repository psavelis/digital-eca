# Bootstrap: creates the S3 bucket and DynamoDB table used as the Terraform
# remote backend for all environments.
#
# Run this ONCE with local state before switching other workspaces to S3:
#   terraform init
#   terraform apply
#
# After apply, note the bucket name from the output and fill it into
# terraform/environments/prod/backend.tf.

terraform {
  required_version = ">= 1.7"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.40"
    }
  }
  # Intentionally local backend — this module IS the backend.
}

provider "aws" {
  region = var.aws_region
}

data "aws_caller_identity" "current" {}

variable "aws_region" {
  description = "AWS region for the remote state bucket."
  type        = string
  default     = "us-east-1"
}

variable "project" {
  description = "Project name used in resource names."
  type        = string
  default     = "digital-eca"
}

# ── S3 Bucket ─────────────────────────────────────────────────────────────────
resource "aws_s3_bucket" "state" {
  # Account ID in the name prevents conflicts across accounts.
  bucket = "${var.project}-terraform-state-${data.aws_caller_identity.current.account_id}"

  tags = {
    Name      = "${var.project}-terraform-state"
    ManagedBy = "terraform-bootstrap"
  }
}

resource "aws_s3_bucket_versioning" "state" {
  bucket = aws_s3_bucket.state.id
  versioning_configuration { status = "Enabled" }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "state" {
  bucket = aws_s3_bucket.state.id
  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
    bucket_key_enabled = true
  }
}

resource "aws_s3_bucket_public_access_block" "state" {
  bucket                  = aws_s3_bucket.state.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_lifecycle_configuration" "state" {
  bucket = aws_s3_bucket.state.id

  rule {
    id     = "expire-noncurrent"
    status = "Enabled"
    filter { prefix = "" }

    noncurrent_version_expiration {
      noncurrent_days = 90
    }
  }
}

# Deny all unencrypted access to state files.
resource "aws_s3_bucket_policy" "state" {
  bucket = aws_s3_bucket.state.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid       = "DenyNonHTTPS"
        Effect    = "Deny"
        Principal = "*"
        Action    = "s3:*"
        Resource = [
          aws_s3_bucket.state.arn,
          "${aws_s3_bucket.state.arn}/*",
        ]
        Condition = {
          Bool = { "aws:SecureTransport" = "false" }
        }
      },
    ]
  })
}

# ── DynamoDB Lock Table ────────────────────────────────────────────────────────
resource "aws_dynamodb_table" "locks" {
  name         = "${var.project}-terraform-locks"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "LockID"

  attribute {
    name = "LockID"
    type = "S"
  }

  point_in_time_recovery { enabled = true }

  server_side_encryption {
    enabled = true
  }

  tags = {
    Name      = "${var.project}-terraform-locks"
    ManagedBy = "terraform-bootstrap"
  }
}

# ── Outputs ───────────────────────────────────────────────────────────────────
output "state_bucket_name" {
  description = "S3 bucket name for Terraform remote state. Set this in environments/prod/backend.tf."
  value       = aws_s3_bucket.state.id
}

output "dynamodb_table_name" {
  description = "DynamoDB table for state locking. Set this in environments/prod/backend.tf."
  value       = aws_dynamodb_table.locks.name
}
