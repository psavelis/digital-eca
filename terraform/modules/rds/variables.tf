variable "name_prefix" {
  description = "Prefix applied to all RDS resource names."
  type        = string
}

variable "subnet_ids" {
  description = "IDs of the isolated (database-tier) subnets to place the cluster in."
  type        = list(string)
}

variable "security_group_id" {
  description = "ID of the security group to attach to the RDS cluster."
  type        = string
}

variable "kms_key_arn" {
  description = "KMS key ARN used to encrypt the Aurora cluster storage."
  type        = string
}

variable "db_name" {
  description = "Name of the initial database to create inside the cluster."
  type        = string
  default     = "digital_eca"
}

variable "master_username" {
  description = "Master username for the Aurora PostgreSQL cluster."
  type        = string
  default     = "eca_app"
}

variable "master_password" {
  description = "Master password for the Aurora PostgreSQL cluster (sensitive; supply from Secrets Manager output)."
  type        = string
  sensitive   = true
}

variable "min_acu" {
  description = "Minimum Aurora Capacity Units for Serverless v2 (0.5 allows scale-to-near-zero)."
  type        = number
  default     = 0.5
}

variable "max_acu" {
  description = "Maximum Aurora Capacity Units for Serverless v2."
  type        = number
  default     = 8
}

variable "backup_retention_period" {
  description = "Number of days to retain automated Aurora backups (1–35)."
  type        = number
  default     = 7
}

variable "deletion_protection" {
  description = "Enable RDS deletion protection. Should be true in production."
  type        = bool
  default     = true
}

variable "skip_final_snapshot" {
  description = "Skip the final snapshot on destroy. Set to false in production."
  type        = bool
  default     = false
}

variable "create_reader" {
  description = "Create a reader instance for read scaling and faster writer failover."
  type        = bool
  default     = true
}

variable "tags" {
  description = "Tags applied to RDS resources."
  type        = map(string)
  default     = {}
}
