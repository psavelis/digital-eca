output "db_password_secret_arn" {
  description = "ARN of the Secrets Manager secret containing the DB password."
  value       = aws_secretsmanager_secret.db_password.arn
}

output "db_dsn_secret_arn" {
  description = "ARN of the Secrets Manager secret containing the full DB DSN."
  value       = aws_secretsmanager_secret.db_dsn.arn
}
