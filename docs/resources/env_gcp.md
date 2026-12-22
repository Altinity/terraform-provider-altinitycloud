---
page_title: "altinitycloud_env_gcp Resource - terraform-provider-altinitycloud"
subcategory: ""
description: |-
  Bring Your Own Cloud (BYOC) GCP environment resource.
---

# altinitycloud_env_gcp (Resource)

Bring Your Own Cloud (BYOC) GCP environment resource.

### Cloud Connect Setup

GCP environments require a dedicated Google Cloud project with the appropriate IAM roles granted to Altinity.Cloud. The examples below use the `google_project` and `google_project_iam_member` resources to create the project and assign the required roles. For a full list of required roles, see the example configurations.

## Example Usage

### GCP environment with public Load Balancer:
```terraform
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

locals {
  zones = ["us-east1-b", "us-east1-d"]
}

resource "altinitycloud_env_gcp" "this" {
  name           = "acme-staging"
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

  depends_on = [
    // "depends_on" is here to enforce "this resource, then google_project_iam_member" order on destroy.
    google_project_iam_member.this
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_gcp_status" "this" {
  name                           = altinitycloud_env_gcp.this.name
  wait_for_applied_spec_revision = altinitycloud_env_gcp.this.spec_revision
}
```

### GCP environment with Datadog monitoring:
```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

variable "datadog_api_key" {
  type      = string
  sensitive = true
}

// The Datadog API key is stored encrypted via the secret resource.
resource "altinitycloud_env_secret" "datadog" {
  pem   = altinitycloud_env_certificate.this.pem
  value = var.datadog_api_key
}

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

  datadog = {
    enabled         = true
    enc_api_key     = altinitycloud_env_secret.datadog.secret_value
    domain          = "datadoghq.com"
    logs_enabled    = true
    metrics_enabled = true
  }

  depends_on = [
    // "depends_on" is here to enforce "this resource, then google_project_iam_member" order on destroy.
    google_project_iam_member.this
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_gcp_status" "this" {
  name                           = altinitycloud_env_gcp.this.name
  wait_for_applied_spec_revision = altinitycloud_env_gcp.this.spec_revision
}
```

### GCP environment with Network peering:
```terraform
terraform {
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 4.0"
    }
    altinitycloud = {
      source = "altinity/altinitycloud"
    }
  }
}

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

locals {
  zones = ["us-east1-b", "us-east1-d"]
}

resource "altinitycloud_env_gcp" "this" {
  name           = "acme-staging"
  gcp_project_id = google_project.this.project_id
  region         = "us-east1"
  zones          = local.zones
  cidr           = "10.67.0.0/21"

  load_balancers = {
    internal = {
      enabled = true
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

  peering_connections = [
    {
      project_id   = "peering-project-id"
      network_name = "peering-network-name"
    }
  ]

  depends_on = [
    // "depends_on" is here to enforce "this resource, then google_project_iam_member" order on destroy.
    google_project_iam_member.this
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_gcp_status" "this" {
  name                           = altinitycloud_env_gcp.this.name
  wait_for_applied_spec_revision = altinitycloud_env_gcp.this.spec_revision
}
```

### GCP environment with ClickHouse clusters and keepers:
```terraform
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
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `cidr` (String) VPC CIDR block from the private IPv4 address ranges as specified in RFC 1918 (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16). At least /21 required. **[IMMUTABLE]**

		Examples:
		- "10.136.0.0/21"
		- "172.20.0.0/21"
- `gcp_project_id` (String) ID of the GCP project ([docs](https://support.google.com/googleapi/answer/7014113?hl=en#:~:text=The%20project%20ID%20is%20a,ID%20or%20create%20your%20own.)) in which to provision GCP resources. **[IMMUTABLE]**
- `name` (String) A globally-unique environment identifier. **[IMMUTABLE]**

		- All environment names must start with your account name as prefix.
		- ⚠️ Changing environment name after creation will force a resource replacement.

		Examples:
		- "acme-staging" (where "acme" is your account name)
- `node_groups` (Attributes List) List of node groups. At least one required. (see [below for nested schema](#nestedatt--node_groups))
- `region` (String) GCP region ([docs](https://cloud.google.com/about/locations)). **[IMMUTABLE]**

		Examples:
		- "us-west1".

### Optional

- `allow_clickhouse_data_loss` (Boolean) Set to `true` to allow an update that deletes ClickHouse data: removing an entry from `clickhouse_clusters` or `clickhouse_keepers`, lowering a cluster's `shards`, or removing a key from its `extra_disks` (renaming a key removes the old disk). Without it, such a plan fails. While `true`, the plan still warns about each of these changes. It does not affect `terraform destroy`, see `force_destroy_clusters` (default `false`).
- `allow_delete_while_disconnected` (Boolean) Set to `true` to allow deletion of the environment while it is disconnected from the cloud connect. If the the environment is not connected during the deletion process you will end up in a delete timeout (default `false`).
- `clickhouse_clusters` (Attributes Map) ClickHouse clusters managed by this resource, keyed by cluster name: 2-15 chars, lowercase alphanumerics and hyphens, starting and ending with an alphanumeric. Changing a key is not a rename: the old cluster is deleted along with its data and a new, empty one is created. Clusters created elsewhere are left alone, and declaring a name that already exists is rejected rather than overwritten; `terraform import` takes only the clusters and Keepers its ID lists (see Import). (see [below for nested schema](#nestedatt--clickhouse_clusters))
- `clickhouse_keepers` (Attributes Map) ClickHouse Keepers managed by this resource, keyed by Keeper name: 2-15 chars, lowercase alphanumerics and hyphens, starting and ending with an alphanumeric. Changing a key is not a rename: the old Keeper is deleted along with its data and a new, empty one is created. Keepers created elsewhere are left alone, and declaring a name that already exists is rejected rather than overwritten; `terraform import` takes only the clusters and Keepers its ID lists (see Import). (see [below for nested schema](#nestedatt--clickhouse_keepers))
- `custom_domain` (String, Deprecated) Deprecated. Use `custom_domains` instead.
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
- `datadog` (Attributes) Datadog agent configuration. (see [below for nested schema](#nestedatt--datadog))
- `force_destroy` (Boolean) Locks the environment for accidental deletion when running `terraform destroy` command. Your environment will be deleted, only when setting this parameter to `true`. Once this parameter is set to `true`, there must be a successful `terraform apply` run (before running the `terraform destroy`) to update this value in the state. Without a successful `terraform apply` after this parameter is set, this flag will have no effect. (default `false`)
- `force_destroy_clusters` (Boolean) By default, the destroy operation will not delete any provisioned clusters and the deletion will fail until the clusters get removed. Set to `true` to remove all provisioned clusters as part of the environment deletion process.
- `labels` (Attributes List) Labels to apply to GCP resources. (see [below for nested schema](#nestedatt--labels))
- `load_balancers` (Attributes) Load balancers configuration. (see [below for nested schema](#nestedatt--load_balancers))
- `load_balancing_strategy` (String) Load balancing strategy for the environment.

		Possible Values:
		- "ROUND_ROBIN": load balance traffic across all zones in round-robin fashion (default)
		- "ZONE_BEST_EFFORT": keep traffic within same zone
- `maintenance_windows` (Attributes List) List of maintenance windows during which automatic maintenance is permitted. By default updates are applied as soon as they are available. (see [below for nested schema](#nestedatt--maintenance_windows))
- `metrics_endpoint` (Attributes) Metrics endpoint configuration. (see [below for nested schema](#nestedatt--metrics_endpoint))
- `mfa` (Boolean) `true` requires MFA confirmation for destructive operations on the environment (default `true`). Can be enabled on an existing environment, but cannot be disabled once enabled.
- `peering_connections` (Attributes List) Network peering configuration. (see [below for nested schema](#nestedatt--peering_connections))
- `private_service_connections` (Attributes Set) Private service connections. Each `name` must be unique. (see [below for nested schema](#nestedatt--private_service_connections))
- `private_service_consumers` (List of String) Project IDs allowed to connect through Private Service Connect, in `projectID=connectionLimit` format. `connectionLimit` is the maximum number of Private Service Connect endpoints the project can create against the environment and defaults to 1 when omitted (e.g. `["project1", "project2=5"]`).
- `skip_deprovision_on_destroy` (Boolean) Set to `true` will delete without waiting for environment deprovisioning. Use this with precaution, it may end up with dangling resources in your cloud provider (default `false`).
- `timeouts` (Block, Optional) (see [below for nested schema](#nestedblock--timeouts))
- `zones` (List of String) Explicit list of GCP zones. At least 2 required. ⚠️ Existing zones cannot be removed or replaced once added; only new zones may be appended.

		Examples:
		- ["us-west1-a", "us-west1-b"]

### Read-Only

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


<a id="nestedatt--clickhouse_clusters"></a>
### Nested Schema for `clickhouse_clusters`

Required:

- `disk` (Attributes) Main data volume. (see [below for nested schema](#nestedatt--clickhouse_clusters--disk))
- `keeper` (String) Name of the Keeper this cluster coordinates through. Must be in `clickhouse_keepers` or already exist in the environment.
- `node_type` (String) Node type of the cluster nodes. Must match the `node_type` of a node group with a `CLICKHOUSE` reservation.

Optional:

- `backup` (Attributes) Scheduled backups of the cluster. Their schedule and retention are managed in the Altinity Cloud Manager. (see [below for nested schema](#nestedatt--clickhouse_clusters--backup))
- `connectivity` (Attributes) How clients connect to the cluster. On existing clusters, omitting `connectivity` or any of its fields preserves the current settings. (see [below for nested schema](#nestedatt--clickhouse_clusters--connectivity))
- `extra_disks` (Attributes Map) Extra data volumes added to the default ClickHouse storage policy, keyed by volume name: 16 chars max, starting with `disk`. A volume named `diskN`, where `N` is a positive integer, is mounted at `/var/lib/clickhouseN`; any other name is mounted at `/var/lib/clickhouse<name>`. Each replica receives one volume per entry, and ClickHouse balances new data across the main and extra volumes with the `least_used` strategy. 8 maximum. (see [below for nested schema](#nestedatt--clickhouse_clusters--extra_disks))
- `image` (String) Server image, tag included, e.g. `altinity/clickhouse-server:25.8.16.10002.altinitystable`. The platform picks a current image when omitted; removing it later keeps the image the cluster runs.
- `profiles` (Attributes Map) Settings profiles users can be assigned to, keyed by profile name. A user's `profile` references the key. (see [below for nested schema](#nestedatt--clickhouse_clusters--profiles))
- `quotas` (Attributes Map) Resource quotas users can be assigned to, keyed by quota name. A user's `quota` references the key. (see [below for nested schema](#nestedatt--clickhouse_clusters--quotas))
- `replicas` (Number) Number of replicas per shard.
- `server_settings` (Map of String) Server-level settings applied to every node, as a map of setting name to value. See https://clickhouse.com/docs/reference/settings/server-settings/settings.
- `shards` (Number) Number of shards.
- `stopped` (Boolean) Whether the cluster is kept stopped.
- `users` (Attributes Map) ClickHouse users, keyed by user name. `grafana`, `datadog`, `default`, `clickhouse_operator`, `swarm_access` and `altinity_cloud_backup` are reserved for platform users and are rejected. (see [below for nested schema](#nestedatt--clickhouse_clusters--users))
- `zones` (List of String) Zones the cluster is spread across. The first three environment zones by default. **[IMMUTABLE]**

<a id="nestedatt--clickhouse_clusters--disk"></a>
### Nested Schema for `clickhouse_clusters.disk`

Required:

- `size_in_gib` (Number) Size in GiB. Can only be increased, never decreased.


<a id="nestedatt--clickhouse_clusters--backup"></a>
### Nested Schema for `clickhouse_clusters.backup`

Optional:

- `enabled` (Boolean) Whether scheduled backups run. When omitted, a new cluster gets the environment's default, which enables them when the environment has usable backup storage, and an existing cluster keeps its current setting. The API refuses to enable them without usable backup storage.


<a id="nestedatt--clickhouse_clusters--connectivity"></a>
### Nested Schema for `clickhouse_clusters.connectivity`

Optional:

- `hostname_aliases` (Set of String) Extra names for the cluster, 2 to 30 characters each and at most 5 per cluster. Each alias gets the same hostnames as the cluster name, such as `<alias>.<env>.altinity.cloud`, so give names, not FQDNs. An alias must not be the cluster's own name or share a hostname with another cluster. Set `[]` to remove all aliases.
- `source_ip_ranges` (Set of String) IPv4 addresses or CIDRs allowed to connect to the cluster, through its internal and public endpoints. Set `[]` to allow any address, the default for new clusters. Connections must also pass the environment's load balancer `source_ip_ranges`. Altinity management addresses, private (RFC 1918) addresses and the environment's VPC CIDR are always allowed, so the list restricts public clients only. Connections over the MySQL protocol are not checked against it. Restrict private clients with the environment's `load_balancers.internal.source_ip_ranges`, and clients connecting through Private Service Connect with the environment's `private_service_consumers`.


<a id="nestedatt--clickhouse_clusters--extra_disks"></a>
### Nested Schema for `clickhouse_clusters.extra_disks`

Required:

- `size_in_gib` (Number) Size in GiB. Can only be increased, never decreased.


<a id="nestedatt--clickhouse_clusters--profiles"></a>
### Nested Schema for `clickhouse_clusters.profiles`

Optional:

- `settings` (Map of String) Session-level settings this profile applies, as a map of setting name to value. See https://clickhouse.com/docs/reference/settings/session-settings.


<a id="nestedatt--clickhouse_clusters--quotas"></a>
### Nested Schema for `clickhouse_clusters.quotas`

Required:

- `intervals` (Attributes List) Intervals the quota limits are measured over. Exactly one is currently supported. (see [below for nested schema](#nestedatt--clickhouse_clusters--quotas--intervals))

Optional:

- `ipv4_prefix_bits` (Number) IPv4 subnet prefix used with `IP_ADDRESS` or `FORWARDED_IP_ADDRESS`. 0-32.
- `ipv6_prefix_bits` (Number) IPv6 subnet prefix used with `IP_ADDRESS` or `FORWARDED_IP_ADDRESS`. 0-128.
- `keyed_by` (String) What the quota is counted per.

		Possible values:
		- "NONE"
		- "CLIENT_KEY"
		- "IP_ADDRESS"
		- "FORWARDED_IP_ADDRESS"
		- "NORMALIZED_QUERY_HASH"

<a id="nestedatt--clickhouse_clusters--quotas--intervals"></a>
### Nested Schema for `clickhouse_clusters.quotas.intervals`

Required:

- `duration` (Number) Length of the interval, in seconds.

Optional:

- `errors` (Number) Maximum queries that throw in the interval. Unlimited when omitted.
- `execution_time` (Number) Maximum total query execution time in the interval, in seconds. Non-negative. Unlimited when omitted.
- `failed_sequential_authentications` (Number) Maximum consecutive failed authentication attempts. Unlimited when omitted.
- `queries` (Number) Maximum queries in the interval. Unlimited when omitted.
- `queries_per_normalized_hash` (Number) Maximum queries per normalized query hash in the interval. Unlimited when omitted.
- `query_inserts` (Number) Maximum INSERT queries in the interval. Unlimited when omitted.
- `query_selects` (Number) Maximum SELECT queries in the interval. Unlimited when omitted.
- `read_bytes` (Number) Maximum bytes read from tables in the interval. Unlimited when omitted.
- `read_rows` (Number) Maximum rows read from tables in the interval. Unlimited when omitted.
- `result_bytes` (Number) Maximum bytes returned in the interval. Unlimited when omitted.
- `result_rows` (Number) Maximum rows returned in the interval. Unlimited when omitted.
- `written_bytes` (Number) Maximum bytes written to tables in the interval. Unlimited when omitted.



<a id="nestedatt--clickhouse_clusters--users"></a>
### Nested Schema for `clickhouse_clusters.users`

Required:

- `password` (Attributes) Credentials for the user. (see [below for nested schema](#nestedatt--clickhouse_clusters--users--password))

Optional:

- `access_management` (Boolean) Whether the user can manage access control: roles, users, grants.
- `databases` (List of String) Databases the user is granted access to. All databases when omitted.
- `grants` (List of String) Grants applied to the user. Cannot be combined with `databases`, `access_management`, `named_collection_control` or `show_named_collections_secrets`.
- `named_collection_control` (Boolean) Whether the user can create and drop named collections.
- `profile` (String) Settings profile assigned to this user. Must be one of the cluster's `profiles` or a profile ClickHouse ships with.
- `quota` (String) Quota assigned to this user. Must be one of the cluster's `quotas`.
- `show_named_collections_secrets` (Boolean) Whether the user can read secrets stored in named collections.

<a id="nestedatt--clickhouse_clusters--users--password"></a>
### Nested Schema for `clickhouse_clusters.users.password`

Required:

- `type` (String) Form the password digest is supplied in.

		Possible values:
		- "SHA256_HEX"
		- "DOUBLE_SHA1_HEX" (only for legacy MySQL clients; otherwise discouraged)

Optional:

- `enc_value` (String, Sensitive) Encrypted password digest, in the form declared by `type`. Required when the user is created; omit it afterwards to keep the current password. Write-only: the API never returns it, so the value is kept from the configuration and never refreshed. It is sent only when it or `type` changes in the configuration, so a password changed outside Terraform stays in place until then. Altinity.Cloud requires passwords of at least 12 characters, but the API only receives the digest and cannot check it: validate the length before hashing.




<a id="nestedatt--clickhouse_keepers"></a>
### Nested Schema for `clickhouse_keepers`

Required:

- `disk` (Attributes) Main data volume. (see [below for nested schema](#nestedatt--clickhouse_keepers--disk))
- `node_type` (String) Node type of the Keeper nodes. Must match the `node_type` of a node group with a `ZOOKEEPER` reservation.

Optional:

- `replicas` (Number) Number of Keeper nodes. Either 1 (single node) or 3 (highly-available ensemble). An ensemble cannot be shrunk back to a single node.
- `stopped` (Boolean) Whether the Keeper is kept stopped.
- `zones` (List of String) Zones the Keeper is spread across. The first three environment zones by default. **[IMMUTABLE]**

<a id="nestedatt--clickhouse_keepers--disk"></a>
### Nested Schema for `clickhouse_keepers.disk`

Required:

- `size_in_gib` (Number) Size in GiB. Can only be increased, never decreased.



<a id="nestedatt--datadog"></a>
### Nested Schema for `datadog`

Optional:

- `domain` (String) Datadog site parameter (e.g. `us3.datadoghq.com`, `datadoghq.eu`). Defaults to `datadoghq.com`.
- `enabled` (Boolean) Set to `true` if the Datadog agent is enabled, `false` otherwise (default `false`).
- `enc_api_key` (String, Sensitive) Datadog encrypted API key. Write-only — set to configure or rotate the key.
- `logs_enabled` (Boolean) Set to `true` to enable ClickHouse log collection, `false` otherwise (default `false`).
- `metrics_enabled` (Boolean) Set to `true` to enable ClickHouse metrics collection, `false` otherwise (default `false`).


<a id="nestedatt--labels"></a>
### Nested Schema for `labels`

Required:

- `key` (String) Name of the key
- `value` (String) Value of the key


<a id="nestedatt--load_balancers"></a>
### Nested Schema for `load_balancers`

Optional:

- `internal` (Attributes) Internal load balancer configuration. Accessible via `*.internal.$env_name.altinity.cloud`. (see [below for nested schema](#nestedatt--load_balancers--internal))
- `public` (Attributes) Public load balancer configuration. Accessible via `*.$env_name.altinity.cloud`. (see [below for nested schema](#nestedatt--load_balancers--public))

<a id="nestedatt--load_balancers--internal"></a>
### Nested Schema for `load_balancers.internal`

Optional:

- `enabled` (Boolean) Set to `true` if load balancer is enabled, `false` otherwise. (default `false`)
- `source_ip_ranges` (List of String) IP addresses/blocks to allow traffic from (default `"0.0.0.0/0"`).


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


<a id="nestedatt--peering_connections"></a>
### Nested Schema for `peering_connections`

Required:

- `network_name` (String) Target network name.

Optional:

- `project_id` (String) Target network's project ID.


<a id="nestedatt--private_service_connections"></a>
### Nested Schema for `private_service_connections`

Required:

- `name` (String) Name of the private service connection.
- `target` (String) GCP service attachment resource name (e.g. `projects/my-service-project/regions/us-central1/serviceAttachments/my-service`).

Optional:

- `alias` (String) Alias of the private service connection.


<a id="nestedblock--timeouts"></a>
### Nested Schema for `timeouts`

Optional:

- `delete` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours). Setting a timeout for a Delete operation is only applicable if changes are saved into state before the destroy operation occurs.

## Changes that delete ClickHouse data

The plan fails on these updates unless `allow_clickhouse_data_loss = true`:

- Removing an entry from `clickhouse_clusters` or `clickhouse_keepers` deletes that cluster or Keeper and its data.
- Lowering a cluster's `shards` deletes the data on the removed shards.
- Removing a key from a cluster's `extra_disks` deletes the data on that disk. Renaming a key removes the old disk.

While the flag is `true`, the plan still shows a warning for each of these changes. To allow them for one apply only, set the flag from a variable and pass `-var allow_clickhouse_data_loss=true` to that apply:

```hcl
variable "allow_clickhouse_data_loss" {
  type    = bool
  default = false
}

resource "altinitycloud_env_gcp" "this" {
  # ... other configuration ...

  allow_clickhouse_data_loss = var.allow_clickhouse_data_loss
}
```

## Deprovision / Destroy

By default, environments are protected against accidental deletion. The following attributes control the destroy behavior:

- **`force_destroy`** - Must be set to `true` and applied **before** running `terraform destroy`. Acts as a safety lock to prevent accidental deletion. Without a successful `terraform apply` after setting this flag, `terraform destroy` will fail.

- **`force_destroy_clusters`** - Set to `true` to automatically delete all provisioned clusters during the environment deletion. By default, `terraform destroy` will fail if there are active clusters in the environment.

- **`skip_deprovision_on_destroy`** - Set to `true` to skip the cloud resource cleanup and delete the environment record immediately. Common use cases: when the environment was created with an immutable misconfiguration (e.g., wrong region or CIDR) and no cloud infrastructure was actually provisioned, or when you prefer to manually clean up the cloud resources created by the environment (not recommended). **Use with caution**: if cloud resources were provisioned, they will be left behind (VPCs, subnets, etc.) and must be cleaned up manually.

- **`allow_delete_while_disconnected`** - Set to `true` to allow deletion when the environment is in a `DISCONNECTED` state. This is commonly needed together with `skip_deprovision_on_destroy` when no infrastructure was created due to a configuration error (e.g., GCP project mismatch). In that scenario the environment never connects, and without this flag the destroy will always time out.

### Typical destroy workflow

1. Set `force_destroy = true` (and optionally `force_destroy_clusters = true`) in your configuration.
2. Run `terraform apply` to update the state.
3. Run `terraform destroy`.

```hcl
resource "altinitycloud_env_gcp" "this" {
  # ... other configuration ...

  force_destroy          = true
  force_destroy_clusters = true
}
```
## Import

Import is supported using the following syntax:

```shell
# Import the environment only. Its ClickHouse clusters and Keepers stay unmanaged.
terraform import altinitycloud_env_gcp.this "replace-with-environment-name"

# Import the environment together with the ClickHouse clusters and Keepers Terraform should manage.
terraform import altinitycloud_env_gcp.this "replace-with-environment-name:clusters=analytics,events;keepers=keeper"
```

The same IDs work in an `import` block.

An environment name on its own imports no ClickHouse clusters or Keepers. Terraform then leaves them alone, and declaring one of their names is rejected. To have Terraform manage existing clusters and Keepers, for example ones created in the console or ones whose state was lost, list them in the ID: `<env>:clusters=<name>,<name>;keepers=<name>`.

- Only the listed entries are imported. The rest stay unmanaged.
- The import fails if the environment has no cluster or Keeper with a listed name.
- The API never returns user passwords, so the first apply after the import sends the passwords in your configuration again.
- To take over more entries later, run `terraform state rm` on the environment, then import it again with an ID that lists every cluster and Keeper Terraform should manage, including the ones it already did.
