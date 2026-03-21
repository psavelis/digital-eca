terraform {
  required_version = ">= 1.7"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.40"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }

  backend "s3" {
    # Values configured via backend.tf partial configuration.
    # Run: terraform init -backend-config=backend.tf
  }
}

provider "aws" {
  region = var.aws_region

  default_tags {
    tags = local.common_tags
  }
}

locals {
  common_tags = {
    Project     = var.project
    Environment = var.environment
    ManagedBy   = "terraform"
    Repository  = "digital-eca"
  }

  name_prefix = "${var.project}-${var.environment}"
}

# ── DB Password ───────────────────────────────────────────────────────────────
# Generated here (root module) to avoid a circular dependency between the
# secrets module (which needs the RDS host) and the RDS module (which needs
# the password). Both modules receive the same value.
resource "random_password" "db" {
  length           = 40
  special          = true
  override_special = "!#%&*()-_=+[]<>:?"
}

# ── KMS Key ───────────────────────────────────────────────────────────────────
module "kms" {
  source = "../../modules/kms"

  name        = local.name_prefix
  description = "Customer-managed key for ${local.name_prefix}: RDS, ECR, Secrets Manager, CloudWatch Logs, SNS"
  tags        = local.common_tags
}

# ── Networking ────────────────────────────────────────────────────────────────
module "networking" {
  source = "../../modules/networking"

  name_prefix           = local.name_prefix
  vpc_cidr              = var.vpc_cidr
  public_subnet_cidrs   = var.public_subnet_cidrs
  private_subnet_cidrs  = var.private_subnet_cidrs
  database_subnet_cidrs = var.database_subnet_cidrs
  single_nat_gateway    = var.single_nat_gateway
  enable_vpc_endpoints  = var.enable_vpc_endpoints
  app_port              = var.app_port
  kms_key_arn           = module.kms.key_arn
  tags                  = local.common_tags
}

# ── ECR ───────────────────────────────────────────────────────────────────────
module "ecr" {
  source = "../../modules/ecr"

  repository_name = local.name_prefix
  kms_key_arn     = module.kms.key_arn
  tags            = local.common_tags
}

# ── RDS ───────────────────────────────────────────────────────────────────────
module "rds" {
  source = "../../modules/rds"

  name_prefix       = local.name_prefix
  subnet_ids        = module.networking.database_subnet_ids
  security_group_id = module.networking.rds_security_group_id
  kms_key_arn       = module.kms.key_arn

  db_name         = var.db_name
  master_username = var.db_username
  master_password = random_password.db.result

  min_acu                 = var.rds_min_acu
  max_acu                 = var.rds_max_acu
  backup_retention_period = var.rds_backup_retention_days
  deletion_protection     = var.rds_deletion_protection
  skip_final_snapshot     = var.rds_skip_final_snapshot
  create_reader           = var.rds_create_reader

  tags = local.common_tags
}

# ── Secrets (depends on RDS for the cluster endpoint) ─────────────────────────
module "secrets" {
  source = "../../modules/secrets"

  name_prefix             = local.name_prefix
  kms_key_arn             = module.kms.key_arn
  recovery_window_in_days = var.secrets_recovery_window_days
  db_password             = random_password.db.result
  db_username             = var.db_username
  db_name                 = var.db_name
  db_host                 = module.rds.cluster_endpoint

  tags = local.common_tags
}

# ── Monitoring (log groups must exist before ECS/WAF reference them) ──────────
module "monitoring" {
  source = "../../modules/monitoring"

  name_prefix        = local.name_prefix
  aws_region         = var.aws_region
  kms_key_arn        = module.kms.key_arn
  kms_key_id         = module.kms.key_id
  alarm_email        = var.alarm_email
  log_retention_days = var.log_retention_days

  ecs_cluster_name        = "${local.name_prefix}-cluster"
  ecs_service_name        = "${local.name_prefix}-api"
  alb_arn_suffix          = module.alb.alb_arn
  target_group_arn_suffix = module.alb.target_group_arn
  rds_cluster_id          = module.rds.cluster_id

  tags = local.common_tags
}

# ── IAM ───────────────────────────────────────────────────────────────────────
module "iam" {
  source = "../../modules/iam"

  name_prefix = local.name_prefix
  kms_key_arn = module.kms.key_arn
  secret_arns = [module.secrets.db_dsn_secret_arn]
  tags        = local.common_tags
}

# ── ALB ───────────────────────────────────────────────────────────────────────
module "alb" {
  source = "../../modules/alb"

  name_prefix                = local.name_prefix
  vpc_id                     = module.networking.vpc_id
  public_subnet_ids          = module.networking.public_subnet_ids
  security_group_id          = module.networking.alb_security_group_id
  app_port                   = var.app_port
  domain_name                = var.domain_name
  subject_alternative_names  = var.subject_alternative_names
  hosted_zone_id             = var.hosted_zone_id
  enable_deletion_protection = var.alb_deletion_protection
  tags                       = local.common_tags
}

# ── WAF ───────────────────────────────────────────────────────────────────────
module "waf" {
  source = "../../modules/waf"

  name_prefix    = local.name_prefix
  alb_arn        = module.alb.alb_arn
  log_group_arn  = module.monitoring.waf_log_group_arn
  waf_rate_limit = var.waf_rate_limit
  tags           = local.common_tags
}

# ── ECS ───────────────────────────────────────────────────────────────────────
module "ecs" {
  source = "../../modules/ecs"

  name_prefix           = local.name_prefix
  container_image       = var.container_image
  app_port              = var.app_port
  task_cpu              = var.ecs_task_cpu
  task_memory           = var.ecs_task_memory
  desired_count         = var.ecs_desired_count
  min_capacity          = var.ecs_min_capacity
  max_capacity          = var.ecs_max_capacity
  execution_role_arn    = module.iam.execution_role_arn
  task_role_arn         = module.iam.task_role_arn
  autoscaling_role_arn  = module.iam.autoscaling_role_arn
  private_subnet_ids    = module.networking.private_subnet_ids
  ecs_security_group_id = module.networking.ecs_tasks_security_group_id
  target_group_arn      = module.alb.target_group_arn
  alb_arn_suffix        = module.alb.alb_arn
  log_group_name        = module.monitoring.app_log_group_name
  db_dsn_secret_arn     = module.secrets.db_dsn_secret_arn

  similarity_threshold = var.similarity_threshold
  liveness_threshold   = var.liveness_threshold
  min_age              = var.min_age
  rate_limit_rps       = var.rate_limit_rps
  rate_limit_burst     = var.rate_limit_burst

  tags = local.common_tags
}
