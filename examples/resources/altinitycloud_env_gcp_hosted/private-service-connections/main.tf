variable "kafka_service_attachment" {
  description = "Existing service attachment the environment connects to, e.g. projects/my-app-project/regions/us-west1/serviceAttachments/kafka. It must accept connections from the environment."
  type        = string
}

locals {
  region = "us-west1"
  zones  = ["us-west1-a", "us-west1-b"]
}

resource "altinitycloud_env_gcp_hosted" "this" {
  name   = "acme-staging"
  region = local.region
  zones  = local.zones

  // The service attachment must already exist.
  private_service_connections = [
    {
      name   = "kafka"
      target = var.kafka_service_attachment
    }
  ]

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
