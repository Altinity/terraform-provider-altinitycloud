resource "altinitycloud_env_gcp_hosted" "this" {
  name   = "acme-staging"
  region = "us-west1"
  zones  = ["us-west1-a", "us-west1-b"]

  // Projects allowed to reach the environment over Private Service Connect.
  // Optional "=N" sets the per-project connection limit (default 1).
  private_service_consumers = ["my-app-project", "my-other-project=5"]

  // Services in your projects the environment connects to.
  private_service_connections = [
    {
      name   = "kafka"
      target = "projects/my-app-project/regions/us-west1/serviceAttachments/kafka"
    }
  ]

  node_groups = [
    {
      node_type         = "e2-standard-2"
      capacity_per_zone = 10
      reservations      = ["SYSTEM", "ZOOKEEPER"]
    },
    {
      node_type         = "n2d-standard-2"
      capacity_per_zone = 10
      reservations      = ["CLICKHOUSE"]
    }
  ]
}

data "altinitycloud_env_gcp_hosted_status" "this" {
  name                           = altinitycloud_env_gcp_hosted.this.name
  wait_for_applied_spec_revision = altinitycloud_env_gcp_hosted.this.spec_revision
}

// Use this URI to create a PSC endpoint in each consumer project.
output "service_attachment_uri" {
  value = data.altinitycloud_env_gcp_hosted_status.this.private_service_attachment_uri
}
