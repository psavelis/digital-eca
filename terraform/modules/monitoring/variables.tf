variable "name_prefix" {
  description = "Prefix applied to monitoring resource names."
  type        = string
}

variable "aws_region" {
  description = "AWS region (used in WAF metric dimension)."
  type        = string
}

variable "kms_key_arn" {
  description = "KMS key ARN for encrypting CloudWatch log groups."
  type        = string
  default     = null
}

variable "kms_key_id" {
  description = "KMS key ID for encrypting the SNS topic."
  type        = string
  default     = null
}

variable "log_retention_days" {
  description = "Number of days to retain application and WAF logs."
  type        = number
  default     = 30
}

variable "alarm_email" {
  description = "Email address to receive CloudWatch alarm notifications. Set to null to disable."
  type        = string
  default     = null
}

variable "ecs_cluster_name" {
  description = "Name of the ECS cluster (used in alarm dimensions)."
  type        = string
}

variable "ecs_service_name" {
  description = "Name of the ECS service (used in alarm dimensions)."
  type        = string
}

variable "alb_arn_suffix" {
  description = "Suffix portion of the ALB ARN (used in alarm and dashboard dimensions)."
  type        = string
}

variable "target_group_arn_suffix" {
  description = "Suffix portion of the target group ARN (used in unhealthy hosts alarm)."
  type        = string
}

variable "rds_cluster_id" {
  description = "ID of the Aurora cluster (used in alarm dimensions)."
  type        = string
}

variable "tags" {
  description = "Tags applied to monitoring resources."
  type        = map(string)
  default     = {}
}
