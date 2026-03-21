# WAFv2 Web ACL for the ALB.
# Scope is REGIONAL because the WAF is attached to an ALB (not CloudFront).
resource "aws_wafv2_web_acl" "this" {
  name        = "${var.name_prefix}-waf"
  description = "WAFv2 Web ACL for ${var.name_prefix} ALB"
  scope       = "REGIONAL"

  default_action {
    allow {}
  }

  # ── AWS Managed Rule Groups ──────────────────────────────────────────────────

  # Core rule set: OWASP Top 10, common web exploits
  rule {
    name     = "AWSManagedRulesCommonRuleSet"
    priority = 10

    override_action {
      none {}
    }

    statement {
      managed_rule_group_statement {
        name        = "AWSManagedRulesCommonRuleSet"
        vendor_name = "AWS"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${var.name_prefix}-awscrsmgr"
      sampled_requests_enabled   = true
    }
  }

  # Known bad inputs: log4j, SSRF, malicious user agents
  rule {
    name     = "AWSManagedRulesKnownBadInputsRuleSet"
    priority = 20

    override_action {
      none {}
    }

    statement {
      managed_rule_group_statement {
        name        = "AWSManagedRulesKnownBadInputsRuleSet"
        vendor_name = "AWS"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${var.name_prefix}-awskbimgr"
      sampled_requests_enabled   = true
    }
  }

  # SQL injection protection
  rule {
    name     = "AWSManagedRulesSQLiRuleSet"
    priority = 30

    override_action {
      none {}
    }

    statement {
      managed_rule_group_statement {
        name        = "AWSManagedRulesSQLiRuleSet"
        vendor_name = "AWS"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${var.name_prefix}-awssqlimgr"
      sampled_requests_enabled   = true
    }
  }

  # Amazon IP reputation list (botnets, scanners, scrapers)
  rule {
    name     = "AWSManagedRulesAmazonIpReputationList"
    priority = 5

    override_action {
      none {}
    }

    statement {
      managed_rule_group_statement {
        name        = "AWSManagedRulesAmazonIpReputationList"
        vendor_name = "AWS"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${var.name_prefix}-awsiprepmgr"
      sampled_requests_enabled   = true
    }
  }

  # ── Rate Limiting ─────────────────────────────────────────────────────────────
  # Complements application-level token-bucket rate limiting.
  # Blocks IPs that exceed threshold requests in a 5-minute window.
  rule {
    name     = "RateLimitPerIP"
    priority = 1

    action {
      block {}
    }

    statement {
      rate_based_statement {
        limit              = var.waf_rate_limit # requests per 5-minute window
        aggregate_key_type = "IP"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${var.name_prefix}-rate-limit"
      sampled_requests_enabled   = true
    }
  }

  # ── Body Size Limit ───────────────────────────────────────────────────────────
  # The verify/document endpoint accepts multipart uploads (≤5 MB).
  # Block requests with bodies larger than 6 MB to prevent abuse.
  rule {
    name     = "BlockLargeRequests"
    priority = 2

    action {
      block {}
    }

    statement {
      size_constraint_statement {
        comparison_operator = "GT"
        size                = 6291456 # 6 MiB
        field_to_match {
          body { oversize_handling = "MATCH" }
        }
        text_transformation {
          priority = 0
          type     = "NONE"
        }
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${var.name_prefix}-large-body"
      sampled_requests_enabled   = true
    }
  }

  visibility_config {
    cloudwatch_metrics_enabled = true
    metric_name                = "${var.name_prefix}-waf"
    sampled_requests_enabled   = true
  }

  tags = var.tags
}

# ── WAF → ALB Association ─────────────────────────────────────────────────────
resource "aws_wafv2_web_acl_association" "alb" {
  resource_arn = var.alb_arn
  web_acl_arn  = aws_wafv2_web_acl.this.arn
}

# ── WAF Logging ───────────────────────────────────────────────────────────────
resource "aws_wafv2_web_acl_logging_configuration" "this" {
  log_destination_configs = [var.log_group_arn]
  resource_arn            = aws_wafv2_web_acl.this.arn

  redacted_fields {
    # Redact Authorization and Cookie headers from WAF logs.
    single_header { name = "authorization" }
  }

  redacted_fields {
    single_header { name = "cookie" }
  }
}
