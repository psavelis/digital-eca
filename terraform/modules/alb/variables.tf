variable "name_prefix" {
  description = "Prefix applied to ALB resource names."
  type        = string
}

variable "vpc_id" {
  description = "ID of the VPC."
  type        = string
}

variable "public_subnet_ids" {
  description = "IDs of the public subnets to place the ALB in (at least 2 AZs)."
  type        = list(string)
}

variable "security_group_id" {
  description = "Security group ID to attach to the ALB."
  type        = string
}

variable "app_port" {
  description = "Port the ECS tasks listen on."
  type        = number
  default     = 8080
}

variable "domain_name" {
  description = "Primary domain name for the ACM certificate and Route 53 record (e.g. eca.example.com)."
  type        = string
}

variable "subject_alternative_names" {
  description = "Additional domain names (SANs) to include in the ACM certificate."
  type        = list(string)
  default     = []
}

variable "hosted_zone_id" {
  description = "Route 53 Hosted Zone ID. When set, DNS validation records and an ALB alias record are created automatically."
  type        = string
  default     = null
}

variable "enable_deletion_protection" {
  description = "Enable ALB deletion protection. Recommended for production."
  type        = bool
  default     = true
}

variable "waf_acl_arn" {
  description = "ARN of the WAFv2 Web ACL to associate with the ALB. Leave null to skip WAF association."
  type        = string
  default     = null
}

variable "tags" {
  description = "Tags applied to ALB resources."
  type        = map(string)
  default     = {}
}
