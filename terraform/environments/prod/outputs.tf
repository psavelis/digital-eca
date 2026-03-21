output "ecr_repository_url" {
  description = "ECR repository URL. Push images here before deploying."
  value       = module.ecr.repository_url
}

output "alb_dns_name" {
  description = "DNS name of the Application Load Balancer."
  value       = module.alb.alb_dns_name
}

output "app_url" {
  description = "HTTPS URL for the Digital ECA API."
  value       = module.alb.app_url
}

output "rds_writer_endpoint" {
  description = "Aurora cluster writer endpoint (not exposed publicly — accessible only from ECS tasks)."
  value       = module.rds.cluster_endpoint
  sensitive   = true
}

output "ecs_cluster_name" {
  description = "ECS cluster name."
  value       = module.ecs.cluster_name
}

output "ecs_service_name" {
  description = "ECS service name."
  value       = module.ecs.service_name
}

output "alarm_topic_arn" {
  description = "SNS topic ARN for CloudWatch alarms."
  value       = module.monitoring.alarm_topic_arn
}

output "kms_key_arn" {
  description = "ARN of the customer-managed KMS key."
  value       = module.kms.key_arn
}
