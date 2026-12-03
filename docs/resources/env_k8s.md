---
page_title: "altinitycloud_env_k8s Resource - terraform-provider-altinitycloud"
subcategory: ""
description: |-
  Bring Your Own Kubernetes (BYOK) environment resource.
---

# altinitycloud_env_k8s (Resource)

> For a detailed guide on provisioning a K8S environment using Terraform, check our official [documentation](https://docs.altinity.com/altinitycloudanywhere/bring-your-own-kubernetes-byok/terraform/).

Bring Your Own Kubernetes (BYOK) environment resource.

### Cloud Connect Module

Kubernetes environments require the [terraform-altinitycloud-connect](https://github.com/altinity/terraform-altinitycloud-connect) module to install the Altinity.Cloud agent in your cluster. This module deploys the necessary components that allow Altinity.Cloud to manage ClickHouse clusters inside your Kubernetes cluster. Add `depends_on` to the environment resource to ensure proper ordering during creation and destruction.

## Example Usage

### BYOK/EKS (AWS)
```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

provider "kubernetes" {
  # https://registry.terraform.io/providers/hashicorp/kubernetes/latest/docs
  config_context = "make sure provider points at the EKS you want to connect"
}

module "altinitycloud_connect" {
  source = "altinity/connect/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem
}

locals {
  zones = ["us-east-1a", "us-east-1b"]
}

resource "altinitycloud_env_k8s" "this" {
  name         = altinitycloud_env_certificate.this.env_name
  distribution = "EKS"

  // storage_classes should match existing storage classes in the cluster.
  storage_classes = [{ name = "gp2" }]

  // "node_groups" should match existing node groups/auto-scaling groups configuration.
  node_groups = [
    {
      node_type         = "t4g.large"
      capacity_per_zone = 10
      reservations      = ["SYSTEM", "ZOOKEEPER"]
      zones             = local.zones
    },
    {
      node_type         = "m6i.large"
      capacity_per_zone = 10
      reservations      = ["CLICKHOUSE"]
      zones             = local.zones
      tolerations = [
        {
          key      = "dedicated"
          value    = "clickhouse"
          effect   = "NO_SCHEDULE"
          operator = "EQUAL"
        }
      ]
    }
  ]
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect" order on destroy.
    module.altinitycloud_connect
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_k8s_status" "this" {
  name                           = altinitycloud_env_k8s.this.name
  wait_for_applied_spec_revision = altinitycloud_env_k8s.this.spec_revision
}
```

### BYOK/GKE (GCP):
```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

provider "kubernetes" {
  # https://registry.terraform.io/providers/hashicorp/kubernetes/latest/docs
  config_context = "make sure provider points at the GKE you want to connect"
}

module "altinitycloud_connect" {
  source = "altinity/connect/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem
}

locals {
  zones = ["us-east1-b", "us-east1-d"]
}

resource "altinitycloud_env_k8s" "this" {
  name         = altinitycloud_env_certificate.this.env_name
  distribution = "GKE"

  // storage_classes should match existing storage classes in the cluster.
  storage_classes = [{ name = "standard-rwo" }]

  // node_groups should match existing node pools configuration.
  node_groups = [
    {
      node_type         = "e2-standard-2"
      capacity_per_zone = 10
      reservations      = ["SYSTEM", "ZOOKEEPER"]
      zones             = local.zones
    },
    {
      node_type         = "n2d-standard-2"
      capacity_per_zone = 10
      reservations      = ["CLICKHOUSE"]
      zones             = local.zones
      tolerations = [
        {
          key      = "dedicated"
          value    = "clickhouse"
          effect   = "NO_SCHEDULE"
          operator = "EQUAL"
        }
      ]
    }
  ]
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect" order on destroy.
    module.altinitycloud_connect
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_k8s_status" "this" {
  name                           = altinitycloud_env_k8s.this.name
  wait_for_applied_spec_revision = altinitycloud_env_k8s.this.spec_revision
}
```

### BYOK/AKS (Azure):
```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

provider "kubernetes" {
  # https://registry.terraform.io/providers/hashicorp/kubernetes/latest/docs
  config_context = "make sure provider points at the AKS you want to connect"
}

module "altinitycloud_connect" {
  source = "altinity/connect/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem
}

locals {
  zones = ["eastus-1", "eastus-2"]
}

resource "altinitycloud_env_k8s" "this" {
  name         = altinitycloud_env_certificate.this.env_name
  distribution = "AKS"

  // storage_classes should match existing storage classes in the cluster.
  storage_classes = [{ name = "managed-csi" }]

  // node_groups should match existing node pools configuration.
  node_groups = [
    {
      node_type         = "Standard_B2pls_v2"
      zones             = local.zones
      capacity_per_zone = 10
      reservations      = ["SYSTEM", "ZOOKEEPER"]
    },
    {
      node_type         = "Standard_B2s_v2"
      zones             = local.zones
      capacity_per_zone = 10
      reservations      = ["CLICKHOUSE"]
      tolerations = [
        {
          key      = "dedicated"
          value    = "clickhouse"
          effect   = "NO_SCHEDULE"
          operator = "EQUAL"
        }
      ]
    }
  ]
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect" order on destroy.
    module.altinitycloud_connect
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_k8s_status" "this" {
  name                           = altinitycloud_env_k8s.this.name
  wait_for_applied_spec_revision = altinitycloud_env_k8s.this.spec_revision
}
```

## Set up AWS EKS cluster with [Altinity's Terraform module for BYOK on EKS](https://registry.terraform.io/modules/Altinity/eks-clickhouse/aws)

The Altinity Terraform module for EKS makes it easy to set up an EKS Kubernetes cluster for a Bring Your Own Kubernetes (BYOK) environment.

> The module defaults favor getting an environment running quickly, not a hardened cluster. The Kubernetes API endpoint is public and reachable from `0.0.0.0/0`, and envelope encryption of Kubernetes secrets is off. Before using this in production, set `eks_public_access_cidrs` to the ranges you administer the cluster from and `eks_enable_secrets_encryption = true`.

```terraform
locals {
  env_name                 = "acme-staging"
  region                   = "us-east-1"
  zones                    = ["${local.region}a", "${local.region}b", "${local.region}c"]
  clickhouse_instance_type = "m6i.large"
  system_instance_type     = "t3.large"
  altinity_labels          = { "altinity.cloud/use" = "anywhere" }
}

provider "aws" {
  # https://registry.terraform.io/providers/hashicorp/aws/latest/docs
  region = local.region
}

provider "kubernetes" {
  # https://registry.terraform.io/providers/hashicorp/kubernetes/latest/docs
  host                   = module.eks_clickhouse.eks_cluster_endpoint
  cluster_ca_certificate = base64decode(module.eks_clickhouse.eks_cluster_ca_certificate)
  exec {
    api_version = "client.authentication.k8s.io/v1beta1"
    args = [
      "eks",
      "get-token",
      "--cluster-name",
      local.env_name,
      "--region",
      local.region
    ]
    command = "aws"
  }
}

module "eks_clickhouse" {
  source = "github.com/Altinity/terraform-aws-eks-clickhouse"

  install_clickhouse_operator = false
  install_clickhouse_cluster  = false

  eks_cluster_name       = local.env_name
  eks_region             = local.region
  eks_cidr               = "10.0.0.0/16"
  eks_availability_zones = local.zones

  eks_private_cidr = [
    "10.0.1.0/24",
    "10.0.2.0/24",
    "10.0.3.0/24"
  ]
  eks_public_cidr = [
    "10.0.101.0/24",
    "10.0.102.0/24",
    "10.0.103.0/24"
  ]

  eks_node_pools = [
    {
      name          = "clickhouse"
      instance_type = local.clickhouse_instance_type
      desired_size  = 0
      max_size      = 10
      min_size      = 0
      zones         = local.zones
      labels        = local.altinity_labels
    },
    {
      name          = "system"
      instance_type = local.system_instance_type
      desired_size  = 0
      max_size      = 10
      min_size      = 0
      zones         = local.zones
      labels        = local.altinity_labels
    }
  ]

  eks_tags = {
    CreatedBy = "mr-robot"
  }
}

module "altinitycloud_connect" {
  source = "altinity/connect/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem

  // "depends_on" is here to enforce "this module, then module.eks_clickhouse" order on destroy.
  depends_on = [module.eks_clickhouse]
}

resource "altinitycloud_env_certificate" "this" {
  env_name = local.env_name
}

resource "altinitycloud_env_k8s" "this" {
  name         = altinitycloud_env_certificate.this.env_name
  distribution = "EKS"

  // storage_classes should match existing storage classes in the cluster.
  storage_classes = [{ name = "gp3-encrypted" }]

  node_groups = [
    {
      name              = local.clickhouse_instance_type,
      node_type         = local.clickhouse_instance_type,
      capacity_per_zone = 10,
      reservations      = ["CLICKHOUSE"],
      zones             = local.zones
      tolerations = [
        {
          key      = "dedicated"
          value    = "clickhouse"
          effect   = "NO_SCHEDULE"
          operator = "EQUAL"
        }
      ]
    },
    {
      name              = local.system_instance_type,
      node_type         = local.system_instance_type,
      capacity_per_zone = 10,
      reservations      = ["SYSTEM", "ZOOKEEPER"],
      zones             = local.zones
    }
  ]

  load_balancers = {
    public = {
      enabled = true
    }
  }

  // "depends_on" is here to enforce "this resource, then module.altinitycloud_connect" order on destroy.
  depends_on = [module.altinitycloud_connect]
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `distribution` (String) Kubernetes distribution. **[IMMUTABLE]**

		Possible values:
		- "AKS"
		- "EKS"
		- "GKE"
		- "CUSTOM"
- `name` (String) A globally-unique environment identifier. **[IMMUTABLE]**

		- All environment names must start with your account name as prefix.
		- ⚠️ Changing environment name after creation will force a resource replacement.

		Examples:
		- "acme-staging" (where "acme" is your account name)
- `node_groups` (Attributes List) List of node groups. At least one required. (see [below for nested schema](#nestedatt--node_groups))

### Optional

- `allow_delete_while_disconnected` (Boolean) Set to `true` to allow deletion of the environment while it is disconnected from the cloud connect. If the the environment is not connected during the deletion process you will end up in a delete timeout (default `false`).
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
- `custom_node_types` (Attributes List) Custom node types (see [below for nested schema](#nestedatt--custom_node_types))
- `datadog` (Attributes) Datadog agent configuration. (see [below for nested schema](#nestedatt--datadog))
- `force_destroy` (Boolean) Locks the environment for accidental deletion when running `terraform destroy` command. Your environment will be deleted, only when setting this parameter to `true`. Once this parameter is set to `true`, there must be a successful `terraform apply` run (before running the `terraform destroy`) to update this value in the state. Without a successful `terraform apply` after this parameter is set, this flag will have no effect. (default `false`)
- `force_destroy_clusters` (Boolean) By default, the destroy operation will not delete any provisioned clusters and the deletion will fail until the clusters get removed. Set to `true` to remove all provisioned clusters as part of the environment deletion process.
- `load_balancers` (Attributes) Load balancers configuration. (see [below for nested schema](#nestedatt--load_balancers))
- `load_balancing_strategy` (String) Load balancing strategy for the environment.

		Possible Values:
		- "ROUND_ROBIN": load balance traffic across all zones in round-robin fashion (default)
		- "ZONE_BEST_EFFORT": keep traffic within same zone
- `logs` (Attributes) Kubernetes environment logs configuration (see [below for nested schema](#nestedatt--logs))
- `maintenance_windows` (Attributes List) List of maintenance windows during which automatic maintenance is permitted. By default updates are applied as soon as they are available. (see [below for nested schema](#nestedatt--maintenance_windows))
- `metrics` (Attributes) Metrics configuration (see [below for nested schema](#nestedatt--metrics))
- `metrics_endpoint` (Attributes) Metrics endpoint configuration. (see [below for nested schema](#nestedatt--metrics_endpoint))
- `mfa` (Boolean) `true` requires MFA confirmation for destructive operations on the environment (default `true`). Can be enabled on an existing environment, but cannot be disabled once enabled.
- `skip_deprovision_on_destroy` (Boolean) Set to `true` will delete without waiting for environment deprovisioning. Use this with precaution, it may end up with dangling resources in your cloud provider (default `false`).
- `storage_classes` (Attributes List) Kubernetes storage classes available to clusters and keepers. If omitted on create, classes are discovered from the Kubernetes cluster; setting them explicitly is recommended. Removing the attribute keeps the current list. Classes must already exist in the Kubernetes cluster (not validated by the API). A class used by a cluster or keeper of this environment cannot be removed from the list. (see [below for nested schema](#nestedatt--storage_classes))
- `timeouts` (Block, Optional) (see [below for nested schema](#nestedblock--timeouts))

### Read-Only

- `id` (String) ID of the environment (automatically generated based on the name)
- `spec_revision` (Number) Spec revision

<a id="nestedatt--node_groups"></a>
### Nested Schema for `node_groups`

Required:

- `capacity_per_zone` (Number) Maximum number of instances per availability zone.
- `node_type` (String) node.kubernetes.io/instance-type value.
- `zones` (List of String) topology.kubernetes.io/zone values. ⚠️ Existing zones cannot be removed or replaced once added; only new zones may be appended.

Optional:

- `name` (String) Unique (among environment node groups) node group identifier.
- `reservations` (Set of String) Types of workload that are allowed to be scheduled onto the nodes that belong to this group.

		Possible values:
		- "SYSTEM" (at least one node group must include a SYSTEM reservation)
		- "CLICKHOUSE"
		- "ZOOKEEPER" (hosts the environment coordination service, which can be either ZooKeeper or ClickHouse Keeper; the engine is chosen by Altinity.Cloud, not by this value)
- `selector` (Attributes List) `nodeSelector` to apply to the pods targeting this group (see [below for nested schema](#nestedatt--node_groups--selector))
- `tolerations` (Attributes List) List of tolerations to apply to the pods targeting this group (see [below for nested schema](#nestedatt--node_groups--tolerations))

<a id="nestedatt--node_groups--selector"></a>
### Nested Schema for `node_groups.selector`

Required:

- `key` (String) Name of the key
- `value` (String) Value of the key


<a id="nestedatt--node_groups--tolerations"></a>
### Nested Schema for `node_groups.tolerations`

Required:

- `effect` (String) Node taint effect.

		Possible values:
		- "NO_SCHEDULE"
		- "PREFER_NO_SCHEDULE"
		- "NO_EXECUTE"
- `key` (String) Taint key, e.g. 'dedicated'
- `operator` (String) Node toleration operator used to match taints.

		Possible values:
		- "EQUALS"
		- "EXISTS"
- `value` (String) Taint value, e.g. 'clickhouse'



<a id="nestedatt--custom_node_types"></a>
### Nested Schema for `custom_node_types`

Required:

- `name` (String) Custom node type unique identifier

Optional:

- `cpu_allocatable` (Number) Number of allocatable virtual cores
- `mem_allocatable_in_bytes` (Number) Amount of allocatable memory in bytes


<a id="nestedatt--datadog"></a>
### Nested Schema for `datadog`

Optional:

- `domain` (String) Datadog intake site domain (e.g. `us3.datadoghq.com`, `app.datadoghq.eu`). Defaults to `datadoghq.com`.
- `enabled` (Boolean) Set to `true` if the Datadog agent is enabled, `false` otherwise (default `false`).
- `enc_api_key` (String, Sensitive) Datadog encrypted API key. Write-only — set to configure or rotate the key.
- `logs_enabled` (Boolean) Set to `true` to enable ClickHouse log collection, `false` otherwise (default `false`).
- `metrics_enabled` (Boolean) Set to `true` to enable ClickHouse metrics collection, `false` otherwise (default `false`).


<a id="nestedatt--load_balancers"></a>
### Nested Schema for `load_balancers`

Optional:

- `internal` (Attributes) Internal load balancer configuration. Accessible via `*.internal.$env_name.altinity.cloud`. (see [below for nested schema](#nestedatt--load_balancers--internal))
- `public` (Attributes) Public load balancer configuration. Accessible via `*.$env_name.altinity.cloud`. (see [below for nested schema](#nestedatt--load_balancers--public))

<a id="nestedatt--load_balancers--internal"></a>
### Nested Schema for `load_balancers.internal`

Optional:

- `annotations` (Attributes List) List of annotations for the load balancer (see [below for nested schema](#nestedatt--load_balancers--internal--annotations))
- `enabled` (Boolean) Set to `true` if load balancer is enabled, `false` otherwise. (default `false`)
- `source_ip_ranges` (List of String) IP addresses/blocks to allow traffic from (default `"0.0.0.0/0"`).

<a id="nestedatt--load_balancers--internal--annotations"></a>
### Nested Schema for `load_balancers.internal.annotations`

Required:

- `key` (String) Name of the key
- `value` (String) Value of the key



<a id="nestedatt--load_balancers--public"></a>
### Nested Schema for `load_balancers.public`

Optional:

- `annotations` (Attributes List) List of annotations for the load balancer (see [below for nested schema](#nestedatt--load_balancers--public--annotations))
- `enabled` (Boolean) Set to `true` if load balancer is enabled, `false` otherwise. (default `false`)
- `source_ip_ranges` (List of String) IP addresses/blocks to allow traffic from (default `"0.0.0.0/0"`).

<a id="nestedatt--load_balancers--public--annotations"></a>
### Nested Schema for `load_balancers.public.annotations`

Required:

- `key` (String) Name of the key
- `value` (String) Value of the key




<a id="nestedatt--logs"></a>
### Nested Schema for `logs`

Optional:

- `storage` (Attributes) Storage backend configuration (see [below for nested schema](#nestedatt--logs--storage))

<a id="nestedatt--logs--storage"></a>
### Nested Schema for `logs.storage`

Optional:

- `gcs` (Attributes) Google Cloud Storage configuration (see [below for nested schema](#nestedatt--logs--storage--gcs))
- `s3` (Attributes) Amazon S3 configuration (see [below for nested schema](#nestedatt--logs--storage--s3))

<a id="nestedatt--logs--storage--gcs"></a>
### Nested Schema for `logs.storage.gcs`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedatt--logs--storage--s3"></a>
### Nested Schema for `logs.storage.s3`

Required:

- `bucket_name` (String) Bucket name
- `region` (String) AWS region ([docs](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.RegionsAndAvailabilityZones.html#Concepts.RegionsAndAvailabilityZones.Regions)). **[IMMUTABLE]**

		Examples:
		- "us-east-1"
		- "sa-east-1"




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


<a id="nestedatt--metrics"></a>
### Nested Schema for `metrics`

Optional:

- `retention_period_in_days` (Number) Metrics retention period in days (default `30`).


<a id="nestedatt--metrics_endpoint"></a>
### Nested Schema for `metrics_endpoint`

Optional:

- `enabled` (Boolean) Set to `true` if metrics endpoint is enabled, `false` otherwise (default `false`).
- `source_ip_ranges` (List of String) IP addresses/blocks to allow traffic from when metrics endpoint is enabled.


<a id="nestedatt--storage_classes"></a>
### Nested Schema for `storage_classes`

Required:

- `name` (String) Storage class name


<a id="nestedblock--timeouts"></a>
### Nested Schema for `timeouts`

Optional:

- `delete` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours). Setting a timeout for a Delete operation is only applicable if changes are saved into state before the destroy operation occurs.

## Deprovision / Destroy

By default, environments are protected against accidental deletion. The following attributes control the destroy behavior:

- **`force_destroy`** - Must be set to `true` and applied **before** running `terraform destroy`. Acts as a safety lock to prevent accidental deletion. Without a successful `terraform apply` after setting this flag, `terraform destroy` will fail.

- **`force_destroy_clusters`** - Set to `true` to automatically delete all provisioned clusters during the environment deletion. By default, `terraform destroy` will fail if there are active clusters in the environment.

- **`skip_deprovision_on_destroy`** - Set to `true` to skip the resource cleanup and delete the environment record immediately. Common use cases: when the environment was created with an immutable misconfiguration and no resources were actually provisioned in your cluster, or when you prefer to manually clean up the Altinity components (not recommended). **Use with caution**: if resources were provisioned, Altinity components will remain running in your cluster and must be cleaned up manually.

- **`allow_delete_while_disconnected`** - Set to `true` to allow deletion when the environment is in a `DISCONNECTED` state. This is commonly needed together with `skip_deprovision_on_destroy` when no resources were provisioned due to a configuration error. In that scenario the environment never connects, and without this flag the destroy will always time out.

### Typical destroy workflow

1. Set `force_destroy = true` (and optionally `force_destroy_clusters = true`) in your configuration.
2. Run `terraform apply` to update the state.
3. Run `terraform destroy`.

```hcl
resource "altinitycloud_env_k8s" "this" {
  # ... other configuration ...

  force_destroy          = true
  force_destroy_clusters = true
}
```

## Import

Import is supported using the following syntax:

```shell
terraform import altinitycloud_env_k8s.this "replace-with-environment-name"
```
