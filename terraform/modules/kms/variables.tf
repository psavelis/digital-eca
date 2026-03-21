variable "name" {
  description = "KMS key alias name (the alias/ prefix is added automatically)."
  type        = string
}

variable "description" {
  description = "Human-readable description of the KMS key's purpose."
  type        = string
  default     = "Customer-managed encryption key"
}

variable "deletion_window_in_days" {
  description = "Waiting period (7–30 days) before the key is permanently deleted after a destroy."
  type        = number
  default     = 30

  validation {
    condition     = var.deletion_window_in_days >= 7 && var.deletion_window_in_days <= 30
    error_message = "deletion_window_in_days must be between 7 and 30."
  }
}

variable "tags" {
  description = "Tags applied to the KMS key."
  type        = map(string)
  default     = {}
}
