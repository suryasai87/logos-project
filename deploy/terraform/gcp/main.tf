# Copyright 2024 The LOGOS Authors
# Licensed under the Apache License, Version 2.0

terraform {
  required_version = ">= 1.5"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 5.0"
    }
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

# --------------------------------------------------------------------------
# Cloud SQL (PostgreSQL)
# --------------------------------------------------------------------------
resource "google_sql_database_instance" "logos" {
  name             = "logos-${var.environment}"
  database_version = "POSTGRES_16"
  region           = var.region

  settings {
    tier              = var.db_tier
    availability_type = var.environment == "production" ? "REGIONAL" : "ZONAL"
    disk_autoresize   = true
    disk_size         = 20

    ip_configuration {
      ipv4_enabled = false
      private_network = var.vpc_self_link
    }

    backup_configuration {
      enabled                        = true
      point_in_time_recovery_enabled = true
    }
  }

  deletion_protection = var.environment == "production"
}

resource "google_sql_database" "logos" {
  name     = "logos"
  instance = google_sql_database_instance.logos.name
}

resource "google_sql_user" "logos" {
  name     = var.db_username
  instance = google_sql_database_instance.logos.name
  password = var.db_password
}

# --------------------------------------------------------------------------
# Cloud Run Service
# --------------------------------------------------------------------------
resource "google_cloud_run_v2_service" "logos" {
  name     = "logos"
  location = var.region
  ingress  = "INGRESS_TRAFFIC_ALL"

  template {
    scaling {
      min_instance_count = var.min_instances
      max_instance_count = var.max_instances
    }

    containers {
      image = var.container_image

      ports {
        container_port = 8080
      }

      resources {
        limits = {
          cpu    = "1"
          memory = "512Mi"
        }
      }

      env {
        name  = "LOGOS_STORAGE_DRIVER"
        value = "postgres"
      }

      env {
        name  = "LOGOS_STORAGE_DSN"
        value = "postgres://${var.db_username}:${var.db_password}@/logos?host=/cloudsql/${google_sql_database_instance.logos.connection_name}"
      }

      env {
        name  = "LOGOS_LOG_FORMAT"
        value = "json"
      }

      startup_probe {
        http_get {
          path = "/healthz"
          port = 8080
        }
        period_seconds    = 5
        failure_threshold = 10
      }

      liveness_probe {
        http_get {
          path = "/healthz"
          port = 8080
        }
        period_seconds = 15
      }
    }

    volumes {
      name = "cloudsql"
      cloud_sql_instance {
        instances = [google_sql_database_instance.logos.connection_name]
      }
    }
  }
}

# Allow unauthenticated access (configure IAP for production)
resource "google_cloud_run_v2_service_iam_member" "public" {
  count    = var.allow_unauthenticated ? 1 : 0
  location = google_cloud_run_v2_service.logos.location
  name     = google_cloud_run_v2_service.logos.name
  role     = "roles/run.invoker"
  member   = "allUsers"
}

# --------------------------------------------------------------------------
# Variables
# --------------------------------------------------------------------------
variable "project_id" {
  type = string
}

variable "region" {
  type    = string
  default = "us-central1"
}

variable "environment" {
  type    = string
  default = "staging"
}

variable "container_image" {
  type = string
}

variable "vpc_self_link" {
  description = "Self-link of the VPC for Cloud SQL private IP"
  type        = string
}

variable "db_tier" {
  type    = string
  default = "db-f1-micro"
}

variable "db_username" {
  type      = string
  default   = "logos"
  sensitive = true
}

variable "db_password" {
  type      = string
  sensitive = true
}

variable "min_instances" {
  type    = number
  default = 0
}

variable "max_instances" {
  type    = number
  default = 10
}

variable "allow_unauthenticated" {
  type    = bool
  default = false
}

# --------------------------------------------------------------------------
# Outputs
# --------------------------------------------------------------------------
output "service_url" {
  value = google_cloud_run_v2_service.logos.uri
}

output "cloud_sql_connection" {
  value = google_sql_database_instance.logos.connection_name
}
