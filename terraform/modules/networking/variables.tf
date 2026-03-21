variable "name_prefix" {
  description = "Prefix applied to all resource names."
  type        = string
}

variable "vpc_cidr" {
  description = "IPv4 CIDR block for the VPC."
  type        = string
  default     = "10.0.0.0/16"
}

variable "public_subnet_cidrs" {
  description = "CIDR blocks for public subnets (one per AZ — used by the ALB)."
  type        = list(string)
  default     = ["10.0.0.0/24", "10.0.1.0/24", "10.0.2.0/24"]
}

variable "private_subnet_cidrs" {
  description = "CIDR blocks for private subnets (one per AZ — used by ECS tasks)."
  type        = list(string)
  default     = ["10.0.10.0/24", "10.0.11.0/24", "10.0.12.0/24"]
}

variable "database_subnet_cidrs" {
  description = "CIDR blocks for isolated database subnets (one per AZ — used by RDS)."
  type        = list(string)
  default     = ["10.0.20.0/24", "10.0.21.0/24", "10.0.22.0/24"]
}

variable "single_nat_gateway" {
  description = "Use a single NAT Gateway for all private subnets (saves ~$32/month; reduces AZ fault isolation)."
  type        = bool
  default     = false
}

variable "app_port" {
  description = "TCP port the application container listens on."
  type        = number
  default     = 8080
}

variable "enable_vpc_endpoints" {
  description = "Create VPC Interface Endpoints for AWS services (Rekognition, Textract, ECR, Secrets Manager, CloudWatch). Keeps API traffic inside the AWS network."
  type        = bool
  default     = true
}

variable "kms_key_arn" {
  description = "KMS key ARN used to encrypt the VPC Flow Logs CloudWatch log group. Set to null to use the default AWS-managed key."
  type        = string
  default     = null
}

variable "tags" {
  description = "Tags applied to every resource created by this module."
  type        = map(string)
  default     = {}
}
