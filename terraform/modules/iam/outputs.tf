output "execution_role_arn" {
  description = "ARN of the ECS task execution role."
  value       = aws_iam_role.execution.arn
}

output "task_role_arn" {
  description = "ARN of the ECS task role (used by the running container for AWS API calls)."
  value       = aws_iam_role.task.arn
}

output "autoscaling_role_arn" {
  description = "ARN of the ECS auto-scaling role."
  value       = aws_iam_role.autoscaling.arn
}
