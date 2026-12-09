---
page_title: "altinitycloud_env_gcp_hosted Resource - terraform-provider-altinitycloud"
subcategory: ""
description: |-
  Altinity-hosted GCP environment resource. The environment runs in a GCP project owned by Altinity.
  ~> Note: Altinity-hosted environments are disabled by default. Contact Altinity support to have them enabled for your account.
---

# altinitycloud_env_gcp_hosted (Resource)

Altinity-hosted GCP environment resource. The environment runs in a GCP project owned by Altinity.

~> **Note:** Altinity-hosted environments are disabled by default. Contact Altinity support to have them enabled for your account.

Unlike `altinitycloud_env_gcp`, an Altinity-hosted environment runs in a GCP project owned by Altinity: there is no cloud connect certificate, no GCP project id and no peering configuration. To reach the environment privately from your own projects, list them in `private_service_consumers` and create a Private Service Connect endpoint against the `private_service_attachment_uri` exposed by `altinitycloud_env_gcp_hosted_status`, then point `*.psc.$env_name.altinity.cloud` at that endpoint from a private DNS zone (see the Private Service Connect example below).

## Example Usage

### Altinity-hosted GCP environment with Public Load Balancer:
```terraform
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
```

### Altinity-hosted GCP environment accessible over Private Service Connect:
```terraform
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
```

### Altinity-hosted GCP environment connecting to a service in your project:
```terraform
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
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `name` (String) A globally-unique environment identifier. **[IMMUTABLE]**

		- All environment names must start with your account name as prefix.
		- ⚠️ Changing environment name after creation will force a resource replacement.

		Examples:
		- "acme-staging" (where "acme" is your account name)
- `node_groups` (Attributes List) List of node groups. At least one required. (see [below for nested schema](#nestedatt--node_groups))
- `region` (String) GCP region ([docs](https://cloud.google.com/about/locations)). **[IMMUTABLE]**

		Examples:
		- "us-west1".
- `zones` (List of String) Explicit list of GCP zones. At least 2 required. ⚠️ Existing zones cannot be removed or replaced once added; only new zones may be appended.

		Examples:
		- ["us-west1-a", "us-west1-b"]

### Optional

- `allow_delete_while_disconnected` (Boolean) Set to `true` to allow deletion of the environment while it is disconnected from the cloud connect. If the the environment is not connected during the deletion process you will end up in a delete timeout (default `false`).
- `custom_domains` (List of String) Custom domains.

		Examples:
		- "example.com"
		- "foo.bar.com"

		For each custom domain you specify, please create the following DNS records:
		`CNAME _acme-challenge.<custom_domain>. $env_name.altinity.cloud.`

		E.g. for the above examples your records should be:
		- `CNAME _acme-challenge.example.com. $env_name.altinity.cloud.`
		- `CNAME _acme-challenge.foo.bar.com. $env_name.altinity.cloud.`

		This will allow altinity to automatically provision a certificate for your custom domain.

		You should also setup a CNAME to point from your custom domain to the environment public loadbalancer:

		 - `CNAME *.<custom_domain>. _.$env_name.altinity.cloud.`

		So for the above examples you would have two additional CNAME records:

		- `CNAME *.example.com. _.$env_name.altinity.cloud.`
		- `CNAME *.foo.bar.com. _.$env_name.altinity.cloud.`

		The domain itself can point to the public load balancer too:

		- `CNAME <custom_domain>. _.$env_name.altinity.cloud.`

		When Private Service Connect is used (`private_service_consumers`), also create these records for each custom domain:

		- `CNAME _acme-challenge.psc.<custom_domain>. psc.$env_name.altinity.cloud.`
		- `CNAME psc.<custom_domain>. _.psc.$env_name.altinity.cloud.`
		- `CNAME *.psc.<custom_domain>. _.psc.$env_name.altinity.cloud.`
- `datadog` (Attributes) Datadog agent configuration. (see [below for nested schema](#nestedatt--datadog))
- `force_destroy` (Boolean) Locks the environment for accidental deletion when running `terraform destroy` command. Your environment will be deleted, only when setting this parameter to `true`. Once this parameter is set to `true`, there must be a successful `terraform apply` run (before running the `terraform destroy`) to update this value in the state. Without a successful `terraform apply` after this parameter is set, this flag will have no effect. (default `false`)
- `force_destroy_clusters` (Boolean) By default, the destroy operation will not delete any provisioned clusters and the deletion will fail until the clusters get removed. Set to `true` to remove all provisioned clusters as part of the environment deletion process.
- `load_balancers` (Attributes) Load balancers configuration. (see [below for nested schema](#nestedatt--load_balancers))
- `maintenance_windows` (Attributes List) List of maintenance windows during which automatic maintenance is permitted. By default updates are applied as soon as they are available. (see [below for nested schema](#nestedatt--maintenance_windows))
- `metrics_endpoint` (Attributes) Metrics endpoint configuration. (see [below for nested schema](#nestedatt--metrics_endpoint))
- `mfa` (Boolean) `true` requires MFA confirmation for destructive operations on the environment (default `true`). Can be enabled on an existing environment, but cannot be disabled once enabled.
- `private_service_connections` (Attributes Set) Private service connections. Each `name` must be unique. (see [below for nested schema](#nestedatt--private_service_connections))
- `private_service_consumers` (List of String) Project IDs allowed to connect through Private Service Connect, in `projectID=connectionLimit` format. `connectionLimit` is the maximum number of Private Service Connect endpoints the project can create against the environment and defaults to 1 when omitted (e.g. `["project1", "project2=5"]`).
- `skip_deprovision_on_destroy` (Boolean) Set to `true` will delete without waiting for environment deprovisioning. Use this with precaution, it may end up with dangling resources in your cloud provider (default `false`).
- `timeouts` (Block, Optional) (see [below for nested schema](#nestedblock--timeouts))

### Read-Only

- `cidr` (String) Network CIDR block assigned to the environment.
- `id` (String) ID of the environment (automatically generated based on the name)
- `spec_revision` (Number) Spec revision

<a id="nestedatt--node_groups"></a>
### Nested Schema for `node_groups`

Required:

- `capacity_per_zone` (Number) Maximum number of instances per availability zone.
- `node_type` (String) Machine type ([docs](https://cloud.google.com/compute/docs/machine-resource)).

		Examples:
		- "e2-standard-2"
- `reservations` (Set of String) Types of workload that are allowed to be scheduled onto the nodes that belong to this group.

		Possible values:
		- "SYSTEM" (at least one node group must include a SYSTEM reservation)
		- "CLICKHOUSE"
		- "ZOOKEEPER" (hosts the environment coordination service, which can be either ZooKeeper or ClickHouse Keeper; the engine is chosen by Altinity.Cloud, not by this value)

Optional:

- `name` (String) Unique (among environment node groups) node group identifier.
- `zones` (List of String) Availability zones. Check possible available zones in your cloud provider documentation. Defaults to the environment zones.


<a id="nestedatt--datadog"></a>
### Nested Schema for `datadog`

Optional:

- `domain` (String) Datadog site parameter (e.g. `us3.datadoghq.com`, `datadoghq.eu`). Defaults to `datadoghq.com`.
- `enabled` (Boolean) Set to `true` if the Datadog agent is enabled, `false` otherwise (default `false`).
- `enc_api_key` (String, Sensitive) Datadog encrypted API key. Write-only — set to configure or rotate the key.
- `logs_enabled` (Boolean) Set to `true` to enable ClickHouse log collection, `false` otherwise (default `false`).
- `metrics_enabled` (Boolean) Set to `true` to enable ClickHouse metrics collection, `false` otherwise (default `false`).


<a id="nestedatt--load_balancers"></a>
### Nested Schema for `load_balancers`

Optional:

- `public` (Attributes) Public load balancer configuration. Accessible via `*.$env_name.altinity.cloud`. (see [below for nested schema](#nestedatt--load_balancers--public))

<a id="nestedatt--load_balancers--public"></a>
### Nested Schema for `load_balancers.public`

Optional:

- `enabled` (Boolean) Set to `true` if load balancer is enabled, `false` otherwise. (default `false`)
- `source_ip_ranges` (List of String) IP addresses/blocks to allow traffic from (default `"0.0.0.0/0"`).



<a id="nestedatt--maintenance_windows"></a>
### Nested Schema for `maintenance_windows`

Required:

- `days` (List of String) Days on which maintenance can take place.

		Possible values:
		- "MONDAY"
		- "TUESDAY"
		- "WEDNESDAY"
		- "THURSDAY"
		- "FRIDAY"
		- "SATURDAY"
		- "SUNDAY"
- `hour` (Number) Hour of the day in [0, 23] range.
- `length_in_hours` (Number) Maintenance window length in hours. 4h min, 24h max.
- `name` (String) Maintenance window identifier

Optional:

- `enabled` (Boolean) Set to `true` if maintenance window is enabled, `false` otherwise. (default `false`)


<a id="nestedatt--metrics_endpoint"></a>
### Nested Schema for `metrics_endpoint`

Optional:

- `enabled` (Boolean) Set to `true` if metrics endpoint is enabled, `false` otherwise (default `false`).
- `source_ip_ranges` (List of String) IP addresses/blocks to allow traffic from when metrics endpoint is enabled.


<a id="nestedatt--private_service_connections"></a>
### Nested Schema for `private_service_connections`

Required:

- `name` (String) Name of the private service connection. Each connection gets a `$name.$env_name.altinity.cloud` DNS record.
- `target` (String) GCP service attachment resource name (e.g. `projects/my-service-project/regions/us-central1/serviceAttachments/my-service`).


<a id="nestedblock--timeouts"></a>
### Nested Schema for `timeouts`

Optional:

- `delete` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours). Setting a timeout for a Delete operation is only applicable if changes are saved into state before the destroy operation occurs.

## Deprovision / Destroy

By default, environments are protected against accidental deletion. The following attributes control the destroy behavior:

- **`force_destroy`** - Must be set to `true` and applied **before** running `terraform destroy`. Acts as a safety lock to prevent accidental deletion. Without a successful `terraform apply` after setting this flag, `terraform destroy` will fail.

- **`force_destroy_clusters`** - Set to `true` to automatically delete all provisioned clusters during the environment deletion. By default, `terraform destroy` will fail if there are active clusters in the environment.

- **`skip_deprovision_on_destroy`** - Set to `true` to skip the cloud resource cleanup and delete the environment record immediately. Useful when the environment was created with an immutable misconfiguration (e.g. wrong region) and no cloud infrastructure was actually provisioned. **Use with caution**: any provisioned resources are left behind.

- **`allow_delete_while_disconnected`** - Set to `true` to allow deletion when the environment is in a `DISCONNECTED` state. Commonly needed together with `skip_deprovision_on_destroy` when no infrastructure was created due to a configuration error; without this flag the destroy will always time out.

### Typical destroy workflow

1. Set `force_destroy = true` (and optionally `force_destroy_clusters = true`) in your configuration.
2. Run `terraform apply` to update the state.
3. Run `terraform destroy`.

```hcl
resource "altinitycloud_env_gcp_hosted" "this" {
  # ... other configuration ...

  force_destroy          = true
  force_destroy_clusters = true
}
```
## Import

Import is supported using the following syntax:

```shell
terraform import altinitycloud_env_gcp_hosted.this "replace-with-environment-name"
```
