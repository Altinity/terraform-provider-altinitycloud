variable "trusted_client_cidrs" {
  description = "CIDR blocks allowed to reach the public load balancer, e.g. office or VPN egress ranges."
  type        = list(string)
}

resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

// Altinity.Cloud requires 12+ characters but only ever receives the digest, so the length is checked here.
// A password is required to create a user; it can be omitted later to keep the current one.
variable "app_password" {
  type      = string
  sensitive = true

  validation {
    condition     = length(var.app_password) >= 12
    error_message = "The password must be at least 12 characters long."
  }
}

resource "altinitycloud_env_secret" "app_password" {
  pem   = altinitycloud_env_certificate.this.pem
  value = sha256(var.app_password)
}

locals {
  region   = "us-east-1"
  zone_ids = ["use1-az1", "use1-az2"]
}

resource "altinitycloud_env_aws_hosted" "this" {
  name     = altinitycloud_env_certificate.this.env_name
  region   = local.region
  zone_ids = local.zone_ids

  load_balancers = {
    public = {
      enabled          = true
      source_ip_ranges = var.trusted_client_cidrs
    }
  }

  node_groups = [
    {
      node_type         = "t4g.large"
      capacity_per_zone = 10
      zone_ids          = local.zone_ids
      reservations      = ["SYSTEM", "ZOOKEEPER"]
    },
    {
      node_type         = "m6i.large"
      capacity_per_zone = 10
      zone_ids          = local.zone_ids
      reservations      = ["CLICKHOUSE"]
    }
  ]

  // Keyed by name: renaming a key deletes that cluster or Keeper and creates a new, empty one.
  clickhouse_keepers = {
    keeper = {
      node_type = "t4g.large"
      zone_ids  = local.zone_ids
      replicas  = 3
      disk = {
        size_in_gib = 30
      }
    }
  }

  clickhouse_clusters = {
    analytics = {
      node_type = "m6i.large"
      zone_ids  = local.zone_ids
      shards    = 1
      replicas  = 2
      keeper    = "keeper" // must name one of clickhouse_keepers
      disk = {
        size_in_gib = 100
      }
      // Extra volumes join the default storage policy; names must start with "disk".
      extra_disks = {
        disk1 = {
          size_in_gib = 500
        }
      }
      // When omitted, a new cluster gets the environment's default and an existing one keeps its setting.
      backup = {
        enabled = true
      }
      users = {
        app = {
          profile   = "app"
          databases = ["analytics"]
          password = {
            type      = "SHA256_HEX"
            enc_value = altinitycloud_env_secret.app_password.secret_value
          }
        }
      }
      profiles = {
        app = {
          settings = {
            max_execution_time = "30"
          }
        }
      }
    }
  }
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
// Cluster endpoints (https://<cluster>.<env>.altinity.cloud:8443) come up shortly after it returns.
data "altinitycloud_env_aws_hosted_status" "this" {
  name                           = altinitycloud_env_aws_hosted.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws_hosted.this.spec_revision
}
