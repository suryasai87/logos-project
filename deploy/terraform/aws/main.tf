# Copyright 2024 The LOGOS Authors
# Licensed under the Apache License, Version 2.0

terraform {
  required_version = ">= 1.5"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = var.aws_region
}

# --------------------------------------------------------------------------
# Networking
# --------------------------------------------------------------------------
data "aws_vpc" "selected" {
  id = var.vpc_id
}

data "aws_subnets" "private" {
  filter {
    name   = "vpc-id"
    values = [var.vpc_id]
  }
  tags = { Tier = "private" }
}

data "aws_subnets" "public" {
  filter {
    name   = "vpc-id"
    values = [var.vpc_id]
  }
  tags = { Tier = "public" }
}

# --------------------------------------------------------------------------
# Security Groups
# --------------------------------------------------------------------------
resource "aws_security_group" "alb" {
  name_prefix = "logos-alb-"
  vpc_id      = var.vpc_id

  ingress {
    from_port   = 443
    to_port     = 443
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_security_group" "ecs" {
  name_prefix = "logos-ecs-"
  vpc_id      = var.vpc_id

  ingress {
    from_port       = 8080
    to_port         = 8080
    protocol        = "tcp"
    security_groups = [aws_security_group.alb.id]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

resource "aws_security_group" "rds" {
  name_prefix = "logos-rds-"
  vpc_id      = var.vpc_id

  ingress {
    from_port       = 5432
    to_port         = 5432
    protocol        = "tcp"
    security_groups = [aws_security_group.ecs.id]
  }
}

# --------------------------------------------------------------------------
# RDS PostgreSQL
# --------------------------------------------------------------------------
resource "aws_db_subnet_group" "logos" {
  name       = "logos"
  subnet_ids = data.aws_subnets.private.ids
}

resource "aws_db_instance" "logos" {
  identifier             = "logos"
  engine                 = "postgres"
  engine_version         = "16.2"
  instance_class         = var.db_instance_class
  allocated_storage      = 20
  max_allocated_storage  = 100
  db_name                = "logos"
  username               = var.db_username
  password               = var.db_password
  db_subnet_group_name   = aws_db_subnet_group.logos.name
  vpc_security_group_ids = [aws_security_group.rds.id]
  skip_final_snapshot    = false
  final_snapshot_identifier = "logos-final"
  storage_encrypted      = true
  multi_az               = var.environment == "production"

  tags = { Project = "logos" }
}

# --------------------------------------------------------------------------
# ECS Cluster + Fargate Service
# --------------------------------------------------------------------------
resource "aws_ecs_cluster" "logos" {
  name = "logos"

  setting {
    name  = "containerInsights"
    value = "enabled"
  }
}

resource "aws_iam_role" "ecs_task_execution" {
  name = "logos-ecs-task-execution"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = "ecs-tasks.amazonaws.com" }
    }]
  })
}

resource "aws_iam_role_policy_attachment" "ecs_task_execution" {
  role       = aws_iam_role.ecs_task_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
}

resource "aws_cloudwatch_log_group" "logos" {
  name              = "/ecs/logos"
  retention_in_days = 30
}

resource "aws_ecs_task_definition" "logos" {
  family                   = "logos"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = var.task_cpu
  memory                   = var.task_memory
  execution_role_arn       = aws_iam_role.ecs_task_execution.arn

  container_definitions = jsonencode([{
    name      = "logos"
    image     = var.container_image
    essential = true
    portMappings = [{ containerPort = 8080, protocol = "tcp" }]
    environment = [
      { name = "LOGOS_STORAGE_DRIVER", value = "postgres" },
      { name = "LOGOS_STORAGE_DSN", value = "postgres://${var.db_username}:${var.db_password}@${aws_db_instance.logos.endpoint}/logos?sslmode=require" },
      { name = "LOGOS_LOG_FORMAT", value = "json" },
    ]
    logConfiguration = {
      logDriver = "awslogs"
      options = {
        "awslogs-group"         = aws_cloudwatch_log_group.logos.name
        "awslogs-region"        = var.aws_region
        "awslogs-stream-prefix" = "logos"
      }
    }
    healthCheck = {
      command     = ["CMD-SHELL", "wget -qO- http://localhost:8080/healthz || exit 1"]
      interval    = 15
      timeout     = 5
      retries     = 3
      startPeriod = 10
    }
  }])
}

resource "aws_ecs_service" "logos" {
  name            = "logos"
  cluster         = aws_ecs_cluster.logos.id
  task_definition = aws_ecs_task_definition.logos.arn
  desired_count   = var.desired_count
  launch_type     = "FARGATE"

  network_configuration {
    subnets         = data.aws_subnets.private.ids
    security_groups = [aws_security_group.ecs.id]
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.logos.arn
    container_name   = "logos"
    container_port   = 8080
  }

  depends_on = [aws_lb_listener.https]
}

# --------------------------------------------------------------------------
# Application Load Balancer
# --------------------------------------------------------------------------
resource "aws_lb" "logos" {
  name               = "logos"
  internal           = false
  load_balancer_type = "application"
  security_groups    = [aws_security_group.alb.id]
  subnets            = data.aws_subnets.public.ids
}

resource "aws_lb_target_group" "logos" {
  name        = "logos"
  port        = 8080
  protocol    = "HTTP"
  vpc_id      = var.vpc_id
  target_type = "ip"

  health_check {
    path                = "/healthz"
    interval            = 15
    healthy_threshold   = 2
    unhealthy_threshold = 3
  }
}

resource "aws_lb_listener" "https" {
  load_balancer_arn = aws_lb.logos.arn
  port              = 443
  protocol          = "HTTPS"
  ssl_policy        = "ELBSecurityPolicy-TLS13-1-2-2021-06"
  certificate_arn   = var.certificate_arn

  default_action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.logos.arn
  }
}

# --------------------------------------------------------------------------
# Outputs
# --------------------------------------------------------------------------
output "alb_dns_name" {
  value = aws_lb.logos.dns_name
}

output "rds_endpoint" {
  value = aws_db_instance.logos.endpoint
}
