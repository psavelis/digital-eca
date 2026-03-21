variable "name_prefix" {
  description = "Prefix applied to all ECS resource names."
  type        = string
}

variable "container_image" {
  description = "Full ECR image URI including tag (e.g. 123456789012.dkr.ecr.us-east-1.amazonaws.com/digital-eca:v1.0.0)."
  type        = string
}

variable "app_port" {
  description = "TCP port the container listens on."
  type        = number
  default     = 8080
}

variable "task_cpu" {
  description = "CPU units for the ECS task (1024 = 1 vCPU)."
  type        = number
  default     = 1024
}

variable "task_memory" {
  description = "Memory in MiB for the ECS task."
  type        = number
  default     = 2048
}

variable "desired_count" {
  description = "Initial number of task replicas. Managed by auto scaling thereafter."
  type        = number
  default     = 2
}

variable "min_capacity" {
  description = "Minimum number of tasks for auto scaling."
  type        = number
  default     = 2
}

variable "max_capacity" {
  description = "Maximum number of tasks for auto scaling."
  type        = number
  default     = 10
}

variable "execution_role_arn" {
  description = "ARN of the ECS task execution role."
  type        = string
}

variable "task_role_arn" {
  description = "ARN of the ECS task role (used by the container for AWS API calls)."
  type        = string
}

variable "autoscaling_role_arn" {
  description = "ARN of the ECS auto-scaling IAM role."
  type        = string
}

variable "private_subnet_ids" {
  description = "IDs of private subnets for task placement."
  type        = list(string)
}

variable "ecs_security_group_id" {
  description = "Security group ID attached to ECS tasks."
  type        = string
}

variable "target_group_arn" {
  description = "ARN of the ALB target group."
  type        = string
}

variable "alb_arn_suffix" {
  description = "The suffix portion of the ALB ARN and target group ARN, used by ALB request count auto scaling (app/name/id/targetgroup/name/id)."
  type        = string
}

variable "log_group_name" {
  description = "Name of the CloudWatch log group for container logs."
  type        = string
}

variable "db_dsn_secret_arn" {
  description = "ARN of the Secrets Manager secret containing the DB_DSN string."
  type        = string
}

# ── Application configuration ──────────────────────────────────────────────────
variable "similarity_threshold" {
  description = "Minimum face-similarity score (0–100) required to pass verification."
  type        = number
  default     = 90
}

variable "liveness_threshold" {
  description = "Minimum liveness-confidence score (0–100) required to pass the liveness check."
  type        = number
  default     = 90
}

variable "min_age" {
  description = "Minimum age in years for ECA compliance (keep at 18)."
  type        = number
  default     = 18
}

variable "rate_limit_rps" {
  description = "Sustained requests per second per IP (application-level token bucket)."
  type        = number
  default     = 5
}

variable "rate_limit_burst" {
  description = "Maximum burst per IP (application-level token bucket)."
  type        = number
  default     = 10
}

variable "tags" {
  description = "Tags applied to ECS resources."
  type        = map(string)
  default     = {}
}
