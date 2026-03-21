# ── Core ──────────────────────────────────────────────────────────────────────
variable "aws_region" {
  description = "AWS region to deploy all resources into."
  type        = string
  default     = "us-east-1"
}

variable "project" {
  description = "Short project identifier, used as a prefix for resource names and tags."
  type        = string
  default     = "digital-eca"
}

variable "environment" {
  description = "Deployment environment (prod, staging, dev)."
  type        = string
  default     = "prod"
}

# ── Networking ────────────────────────────────────────────────────────────────
variable "vpc_cidr" {
  description = "IPv4 CIDR block for the VPC."
  type        = string
  default     = "10.0.0.0/16"
}

variable "public_subnet_cidrs" {
  description = "CIDR blocks for public subnets (ALB placement, one per AZ)."
  type        = list(string)
  default     = ["10.0.0.0/24", "10.0.1.0/24", "10.0.2.0/24"]
}

variable "private_subnet_cidrs" {
  description = "CIDR blocks for private subnets (ECS task placement, one per AZ)."
  type        = list(string)
  default     = ["10.0.10.0/24", "10.0.11.0/24", "10.0.12.0/24"]
}

variable "database_subnet_cidrs" {
  description = "CIDR blocks for isolated database subnets (RDS placement, one per AZ)."
  type        = list(string)
  default     = ["10.0.20.0/24", "10.0.21.0/24", "10.0.22.0/24"]
}

variable "single_nat_gateway" {
  description = "Use a single shared NAT Gateway (cost saving; reduces AZ fault isolation)."
  type        = bool
  default     = false
}

variable "enable_vpc_endpoints" {
  description = "Create VPC Interface Endpoints for Rekognition, Textract, ECR, Secrets Manager, and CloudWatch."
  type        = bool
  default     = true
}

variable "app_port" {
  description = "TCP port the API container listens on."
  type        = number
  default     = 8080
}

# ── DNS & TLS ─────────────────────────────────────────────────────────────────
variable "domain_name" {
  description = "Primary domain name for the ACM certificate and ALB DNS record (e.g. eca.example.com). REQUIRED."
  type        = string
}

variable "subject_alternative_names" {
  description = "Additional SANs to include in the ACM certificate (e.g. [\"www.eca.example.com\"])."
  type        = list(string)
  default     = []
}

variable "hosted_zone_id" {
  description = "Route 53 Hosted Zone ID. When provided, DNS validation and an ALB alias record are created automatically."
  type        = string
  default     = null
}

variable "alb_deletion_protection" {
  description = "Enable ALB deletion protection."
  type        = bool
  default     = true
}

# ── RDS ───────────────────────────────────────────────────────────────────────
variable "db_username" {
  description = "PostgreSQL master username."
  type        = string
  default     = "eca_app"
}

variable "db_name" {
  description = "PostgreSQL database name."
  type        = string
  default     = "digital_eca"
}

variable "rds_min_acu" {
  description = "Minimum Aurora Capacity Units (Serverless v2). 0.5 ≈ scale-to-near-zero."
  type        = number
  default     = 0.5
}

variable "rds_max_acu" {
  description = "Maximum Aurora Capacity Units (Serverless v2)."
  type        = number
  default     = 8
}

variable "rds_backup_retention_days" {
  description = "Aurora automated backup retention period in days."
  type        = number
  default     = 7
}

variable "rds_deletion_protection" {
  description = "Enable Aurora cluster deletion protection."
  type        = bool
  default     = true
}

variable "rds_skip_final_snapshot" {
  description = "Skip final snapshot on Aurora cluster deletion. Must be false in production."
  type        = bool
  default     = false
}

variable "rds_create_reader" {
  description = "Create an Aurora reader instance for read scaling and faster failover."
  type        = bool
  default     = true
}

# ── Secrets ───────────────────────────────────────────────────────────────────
variable "secrets_recovery_window_days" {
  description = "Days before a deleted secret is permanently purged."
  type        = number
  default     = 30
}

# ── ECS ───────────────────────────────────────────────────────────────────────
variable "container_image" {
  description = "Full ECR image URI with tag (e.g. 123456789012.dkr.ecr.us-east-1.amazonaws.com/digital-eca-prod:v1.2.3). REQUIRED."
  type        = string
}

variable "ecs_task_cpu" {
  description = "CPU units per ECS task (1024 = 1 vCPU)."
  type        = number
  default     = 1024
}

variable "ecs_task_memory" {
  description = "Memory MiB per ECS task."
  type        = number
  default     = 2048
}

variable "ecs_desired_count" {
  description = "Initial number of ECS task replicas."
  type        = number
  default     = 2
}

variable "ecs_min_capacity" {
  description = "Minimum ECS task count for auto scaling."
  type        = number
  default     = 2
}

variable "ecs_max_capacity" {
  description = "Maximum ECS task count for auto scaling."
  type        = number
  default     = 10
}

# ── Application ───────────────────────────────────────────────────────────────
variable "similarity_threshold" {
  description = "Minimum face-similarity score (0–100) for verification to pass."
  type        = number
  default     = 90
}

variable "liveness_threshold" {
  description = "Minimum liveness-confidence score (0–100) for verification to pass."
  type        = number
  default     = 90
}

variable "min_age" {
  description = "Minimum verified age in years (Lei 15.211/2025 requires 18)."
  type        = number
  default     = 18
}

variable "rate_limit_rps" {
  description = "Sustained requests per second per IP (application-level)."
  type        = number
  default     = 5
}

variable "rate_limit_burst" {
  description = "Maximum burst per IP (application-level)."
  type        = number
  default     = 10
}

# ── WAF ───────────────────────────────────────────────────────────────────────
variable "waf_rate_limit" {
  description = "Maximum requests from one IP in any 5-minute window before WAF blocks."
  type        = number
  default     = 500
}

# ── Monitoring ────────────────────────────────────────────────────────────────
variable "alarm_email" {
  description = "Email address to subscribe to CloudWatch alarm notifications. REQUIRED."
  type        = string
}

variable "log_retention_days" {
  description = "Days to retain CloudWatch logs (application, WAF, VPC flow)."
  type        = number
  default     = 30
}
