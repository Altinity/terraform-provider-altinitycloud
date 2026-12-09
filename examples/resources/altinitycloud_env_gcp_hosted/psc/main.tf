variable "consumer_project_id" {
  description = "Project where the Private Service Connect endpoint is created."
  type        = string
}

variable "consumer_network" {
  description = "Self link of the VPC network whose clients reach the environment, e.g. projects/my-app-project/global/networks/default."
  type        = string
}

variable "consumer_subnetwork" {
  description = "Self link or name of the subnetwork the endpoint takes its IP address from. Must be in the environment region."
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

  // Projects allowed to reach the environment over Private Service Connect.
  // Optional "=N" sets the per-project connection limit (default 1).
  private_service_consumers = [var.consumer_project_id]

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
// The service attachment URI is only available once the environment is fully reconciled.
data "altinitycloud_env_gcp_hosted_status" "this" {
  name                           = altinitycloud_env_gcp_hosted.this.name
  wait_for_applied_spec_revision = altinitycloud_env_gcp_hosted.this.spec_revision
}

resource "google_compute_address" "psc" {
  project      = var.consumer_project_id
  name         = "${altinitycloud_env_gcp_hosted.this.name}-psc"
  region       = local.region
  subnetwork   = var.consumer_subnetwork
  address_type = "INTERNAL"
}

// Private Service Connect endpoint. It must be in the same region as the environment.
resource "google_compute_forwarding_rule" "psc" {
  project               = var.consumer_project_id
  name                  = "${altinitycloud_env_gcp_hosted.this.name}-psc"
  region                = local.region
  network               = var.consumer_network
  ip_address            = google_compute_address.psc.id
  target                = data.altinitycloud_env_gcp_hosted_status.this.private_service_attachment_uri
  load_balancing_scheme = ""
}

// Private zone that overrides psc.$env_name.altinity.cloud inside the consumer network only.
resource "google_dns_managed_zone" "psc" {
  project    = var.consumer_project_id
  name       = "${altinitycloud_env_gcp_hosted.this.name}-psc"
  dns_name   = "psc.${altinitycloud_env_gcp_hosted.this.name}.altinity.cloud."
  visibility = "private"

  private_visibility_config {
    networks {
      network_url = var.consumer_network
    }
  }
}

// Every hostname under psc.$env_name.altinity.cloud resolves to the endpoint.
resource "google_dns_record_set" "psc" {
  project      = var.consumer_project_id
  managed_zone = google_dns_managed_zone.psc.name
  name         = "*.${google_dns_managed_zone.psc.dns_name}"
  type         = "A"
  ttl          = 300
  rrdatas      = [google_compute_address.psc.address]
}
