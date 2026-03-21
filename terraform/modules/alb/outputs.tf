output "alb_arn" {
  description = "ARN of the Application Load Balancer."
  value       = aws_lb.this.arn
}

output "alb_dns_name" {
  description = "Public DNS name of the ALB."
  value       = aws_lb.this.dns_name
}

output "alb_zone_id" {
  description = "Canonical hosted zone ID of the ALB (for Route 53 alias records)."
  value       = aws_lb.this.zone_id
}

output "https_listener_arn" {
  description = "ARN of the HTTPS listener."
  value       = aws_lb_listener.https.arn
}

output "target_group_arn" {
  description = "ARN of the ECS target group."
  value       = aws_lb_target_group.app.arn
}

output "certificate_arn" {
  description = "ARN of the ACM certificate issued for the domain."
  value       = aws_acm_certificate.this.arn
}

output "app_url" {
  description = "HTTPS URL for the application."
  value       = "https://${var.domain_name}"
}
