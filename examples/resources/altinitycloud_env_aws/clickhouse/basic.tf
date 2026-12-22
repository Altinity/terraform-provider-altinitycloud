resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

// Altinity.Cloud requires 12+ characters but only ever receives the digest, so the length is checked here.
variable "admin_password" {
  type      = string
  sensitive = true

  validation {
    condition     = length(var.admin_password) >= 12
    error_message = "The password must be at least 12 characters long."
  }
}

resource "altinitycloud_env_secret" "admin_password" {
  pem   = altinitycloud_env_certificate.this.pem
  value = sha256(var.admin_password)
}

locals {
  zones = ["us-east-1a", "us-east-1b"]
}

provider "aws" {
  region = "us-east-1"
}

module "altinitycloud_connect_aws" {
  source = "altinity/connect-aws/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem
}

resource "altinitycloud_env_aws" "this" {
  name           = altinitycloud_env_certificate.this.env_name
  aws_account_id = "123456789012"
  region         = "us-east-1"
  zones          = local.zones
  cidr           = "10.67.0.0/21"
  load_balancers = {
    public = {
      enabled          = true
      source_ip_ranges = ["0.0.0.0/0"]
    }
  }
  node_groups = [
    {
      node_type         = "t4g.large"
      capacity_per_zone = 10
      zones             = local.zones
      reservations      = ["SYSTEM", "ZOOKEEPER"]
    },
    {
      node_type         = "m6i.large"
      capacity_per_zone = 10
      zones             = local.zones
      reservations      = ["CLICKHOUSE"]
    }
  ]

  // Every cluster needs a Keeper; a single node, the default, is enough for a single replica.
  clickhouse_keepers = {
    keeper = {
      node_type = "t4g.large" // must match the node_type of a node group with the ZOOKEEPER reservation
      disk = {
        size_in_gib = 30
      }
    }
  }

  clickhouse_clusters = {
    hello = {
      node_type = "m6i.large" // must match the node_type of a node group with the CLICKHOUSE reservation
      keeper    = "keeper"    // must name one of clickhouse_keepers
      disk = {
        size_in_gib = 100
      }
      users = {
        admin = {
          password = {
            type      = "SHA256_HEX"
            enc_value = altinitycloud_env_secret.admin_password.secret_value
          }
        }
      }
    }
  }

  cloud_connect = true
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]
}

// Waits for the environment and cluster to be reconciled and reports provisioning errors.
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}

output "clickhouse_endpoint" {
  value = "https://hello.${altinitycloud_env_aws.this.name}.altinity.cloud:8443"
}
