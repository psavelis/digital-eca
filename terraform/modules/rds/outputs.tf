output "cluster_endpoint" {
  description = "Writer endpoint of the Aurora cluster."
  value       = aws_rds_cluster.this.endpoint
}

output "cluster_reader_endpoint" {
  description = "Read-only endpoint of the Aurora cluster."
  value       = aws_rds_cluster.this.reader_endpoint
}

output "cluster_id" {
  description = "Identifier of the Aurora cluster."
  value       = aws_rds_cluster.this.cluster_identifier
}

output "cluster_arn" {
  description = "ARN of the Aurora cluster."
  value       = aws_rds_cluster.this.arn
}

output "db_name" {
  description = "Name of the initial database inside the cluster."
  value       = aws_rds_cluster.this.database_name
}
