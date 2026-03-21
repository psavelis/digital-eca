output "app_log_group_name" {
  description = "Name of the CloudWatch log group for ECS application logs."
  value       = aws_cloudwatch_log_group.app.name
}

output "app_log_group_arn" {
  description = "ARN of the CloudWatch log group for ECS application logs."
  value       = aws_cloudwatch_log_group.app.arn
}

output "waf_log_group_name" {
  description = "Name of the CloudWatch log group for WAF logs."
  value       = aws_cloudwatch_log_group.waf.name
}

output "waf_log_group_arn" {
  description = "ARN of the CloudWatch log group for WAF logs."
  value       = aws_cloudwatch_log_group.waf.arn
}

output "alarm_topic_arn" {
  description = "ARN of the SNS topic that receives CloudWatch alarm notifications."
  value       = aws_sns_topic.alarms.arn
}
