package generator

import (
	"bytes"
	"text/template"
)

const terraformTemplate = `terraform {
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

resource "azurerm_resource_group" "rg" {
  name     = "rg-{{.AppName}}-${var.environment}"
  location = "East US"
}

resource "azurerm_postgresql_flexible_server" "db" {
  name                   = "psql-{{.AppName}}-${var.environment}"
  resource_group_name    = azurerm_resource_group.rg.name
  location               = azurerm_resource_group.rg.location
  version                = "14"
  administrator_login    = "psqladmin"
  administrator_password = var.db_password
  storage_mb             = 32768
  sku_name               = "B_Standard_B1ms"
}

variable "environment" {
  description = "Deployment environment (e.g., dev, prod)"
  type        = string
  default     = "dev"
}

variable "db_password" {
  description = "Password for PostgreSQL admin"
  type        = string
  sensitive   = true
}
`

// GenerateTerraform renders the Azure PostgreSQL Terraform configuration
func GenerateTerraform(config AppConfig) (string, error) {
	tmpl, err := template.New("terraform").Parse(terraformTemplate)
	if err != nil {
		return "", err
	}
	
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, config); err != nil {
		return "", err
	}
	
	return buf.String(), nil
}