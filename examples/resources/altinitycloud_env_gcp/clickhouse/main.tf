provider "google" {
}

resource "google_project" "this" {
  project_id          = "YYYYYYYYYYYYYYYYYY"
  name                = "ZZZZZZZZZZZZZZZZZZ"
  auto_create_network = false
}

resource "google_project_iam_member" "this" {
  for_each = toset([
    # https://cloud.google.com/iam/docs/understanding-roles
    "roles/compute.admin",
    "roles/container.admin",
    "roles/dns.admin",
    "roles/storage.admin",
    "roles/storage.hmacKeyAdmin",
    "roles/iam.serviceAccountAdmin",
    "roles/iam.serviceAccountKeyAdmin",
    "roles/iam.serviceAccountTokenCreator",
    "roles/iam.serviceAccountUser",
    "roles/iam.workloadIdentityPoolAdmin",
    "roles/serviceusage.serviceUsageAdmin",
    "roles/resourcemanager.projectIamAdmin",
    "roles/iap.tunnelResourceAccessor",
    "roles/iam.roleAdmin"
  ])
  project = google_project.this.id
  role    = each.key
  member  = "group:anywhere-admin@altinity.com"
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
  zones = ["us-east1-b", "us-east1-d"]
}

resource "altinitycloud_env_gcp" "this" {
  name           = altinitycloud_env_certificate.this.env_name
  gcp_project_id = google_project.this.project_id
  region         = "us-east1"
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
      node_type         = "e2-standard-2"
      capacity_per_zone = 10
      zones             = local.zones
      reservations      = ["SYSTEM", "ZOOKEEPER"]
    },
    {
      node_type         = "n2d-standard-2"
      capacity_per_zone = 10
      zones             = local.zones
      reservations      = ["CLICKHOUSE"]
    }
  ]

  // Keyed by name: renaming a key deletes that cluster or Keeper and creates a new, empty one.
  clickhouse_keepers = {
    keeper = {
      node_type = "e2-standard-2"
      zones     = local.zones
      replicas  = 3
      disk = {
        size_in_gib = 30
      }
    }
  }

  clickhouse_clusters = {
    analytics = {
      node_type = "n2d-standard-2"
      zones     = local.zones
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

  depends_on = [
    // "depends_on" is here to enforce "this resource, then google_project_iam_member" order on destroy.
    google_project_iam_member.this
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
// Cluster endpoints (https://<cluster>.<env>.altinity.cloud:8443) come up shortly after it returns.
data "altinitycloud_env_gcp_status" "this" {
  name                           = altinitycloud_env_gcp.this.name
  wait_for_applied_spec_revision = altinitycloud_env_gcp.this.spec_revision
}
