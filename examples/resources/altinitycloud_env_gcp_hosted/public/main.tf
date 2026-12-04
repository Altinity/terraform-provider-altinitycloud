variable "trusted_client_cidrs" {
  description = "CIDR blocks allowed to reach the public load balancer, e.g. office or VPN egress ranges."
  type        = list(string)
}

locals {
  region = "us-west1"
  zones  = ["us-west1-a", "us-west1-b"]
}

resource "altinitycloud_env_gcp_hosted" "this" {
  name   = "acme-staging"
  region = local.region
  zones  = local.zones

  load_balancers = {
    public = {
      enabled          = true
      source_ip_ranges = var.trusted_client_cidrs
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
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_gcp_hosted_status" "this" {
  name                           = altinitycloud_env_gcp_hosted.this.name
  wait_for_applied_spec_revision = altinitycloud_env_gcp_hosted.this.spec_revision
}
