variable "name_prefix" {
  description = "Prefix applied to WAF resource names."
  type        = string
}

variable "alb_arn" {
  description = "ARN of the ALB to associate this Web ACL with."
  type        = string
}

variable "log_group_arn" {
  description = "ARN of the CloudWatch Logs log group to deliver WAF logs to. Must start with aws-waf-logs-."
  type        = string
}

variable "waf_rate_limit" {
  description = "Maximum number of requests from a single IP allowed in any 5-minute window before blocking."
  type        = number
  default     = 500
}

variable "tags" {
  description = "Tags applied to WAF resources."
  type        = map(string)
  default     = {}
}
