resource "altinitycloud_env_gcp_hosted" "this" {
  name   = "acme-staging"
  region = "us-west1"
  zones  = ["us-west1-a", "us-west1-b"]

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

data "altinitycloud_env_gcp_hosted_status" "current" {
  name                           = altinitycloud_env_gcp_hosted.this.name
  wait_for_applied_spec_revision = altinitycloud_env_gcp_hosted.this.spec_revision
}
