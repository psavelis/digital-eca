variable "name_prefix" {
  description = "Prefix applied to IAM role names."
  type        = string
}

variable "kms_key_arn" {
  description = "ARN of the KMS key used to decrypt Secrets Manager secrets."
  type        = string
}

variable "secret_arns" {
  description = "ARNs of Secrets Manager secrets the ECS execution role is allowed to read at task launch."
  type        = list(string)
  default     = []
}

variable "tags" {
  description = "Tags applied to IAM roles."
  type        = map(string)
  default     = {}
}
