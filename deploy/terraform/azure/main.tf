# Copyright 2024 The LOGOS Authors
# Licensed under the Apache License, Version 2.0

terraform {
  required_version = ">= 1.5"
  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 3.0"
    }
  }
}

provider "azurerm" {
  features {}
}

# --------------------------------------------------------------------------
# Resource Group
# --------------------------------------------------------------------------
resource "azurerm_resource_group" "logos" {
  name     = "rg-logos-${var.environment}"
  location = var.location
}

# --------------------------------------------------------------------------
# Azure Database for PostgreSQL Flexible Server
# --------------------------------------------------------------------------
resource "azurerm_postgresql_flexible_server" "logos" {
  name                   = "logos-pg-${var.environment}"
  resource_group_name    = azurerm_resource_group.logos.name
  location               = azurerm_resource_group.logos.location
  version                = "16"
  administrator_login    = var.db_username
  administrator_password = var.db_password
  sku_name               = var.db_sku
  storage_mb             = 32768
  zone                   = "1"

  tags = { Project = "logos" }
}

resource "azurerm_postgresql_flexible_server_database" "logos" {
  name      = "logos"
  server_id = azurerm_postgresql_flexible_server.logos.id
  charset   = "UTF8"
  collation = "en_US.utf8"
}

resource "azurerm_postgresql_flexible_server_firewall_rule" "allow_azure" {
  name             = "AllowAzureServices"
  server_id        = azurerm_postgresql_flexible_server.logos.id
  start_ip_address = "0.0.0.0"
  end_ip_address   = "0.0.0.0"
}

# --------------------------------------------------------------------------
# Container Apps Environment
# --------------------------------------------------------------------------
resource "azurerm_log_analytics_workspace" "logos" {
  name                = "logos-logs-${var.environment}"
  resource_group_name = azurerm_resource_group.logos.name
  location            = azurerm_resource_group.logos.location
  sku                 = "PerGB2018"
  retention_in_days   = 30
}

resource "azurerm_container_app_environment" "logos" {
  name                       = "logos-env-${var.environment}"
  resource_group_name        = azurerm_resource_group.logos.name
  location                   = azurerm_resource_group.logos.location
  log_analytics_workspace_id = azurerm_log_analytics_workspace.logos.id
}

# --------------------------------------------------------------------------
# Container App
# --------------------------------------------------------------------------
resource "azurerm_container_app" "logos" {
  name                         = "logos"
  container_app_environment_id = azurerm_container_app_environment.logos.id
  resource_group_name          = azurerm_resource_group.logos.name
  revision_mode                = "Single"

  template {
    min_replicas = var.min_replicas
    max_replicas = var.max_replicas

    container {
      name   = "logos"
      image  = var.container_image
      cpu    = 0.5
      memory = "1Gi"

      env {
        name  = "LOGOS_STORAGE_DRIVER"
        value = "postgres"
      }
      env {
        name        = "LOGOS_STORAGE_DSN"
        secret_name = "db-dsn"
      }
      env {
        name  = "LOGOS_LOG_FORMAT"
        value = "json"
      }

      liveness_probe {
        transport = "HTTP"
        path      = "/healthz"
        port      = 8080
      }

      readiness_probe {
        transport = "HTTP"
        path      = "/readyz"
        port      = 8080
      }
    }
  }

  secret {
    name  = "db-dsn"
    value = "postgres://${var.db_username}:${var.db_password}@${azurerm_postgresql_flexible_server.logos.fqdn}:5432/logos?sslmode=require"
  }

  ingress {
    external_enabled = true
    target_port      = 8080
    transport        = "auto"

    traffic_weight {
      latest_revision = true
      percentage      = 100
    }
  }
}

# --------------------------------------------------------------------------
# Variables
# --------------------------------------------------------------------------
variable "location" {
  type    = string
  default = "eastus2"
}

variable "environment" {
  type    = string
  default = "staging"
}

variable "container_image" {
  type = string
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

variable "db_sku" {
  type    = string
  default = "B_Standard_B1ms"
}

variable "min_replicas" {
  type    = number
  default = 1
}

variable "max_replicas" {
  type    = number
  default = 5
}

# --------------------------------------------------------------------------
# Outputs
# --------------------------------------------------------------------------
output "app_url" {
  value = azurerm_container_app.logos.latest_revision_fqdn
}

output "pg_fqdn" {
  value = azurerm_postgresql_flexible_server.logos.fqdn
}
