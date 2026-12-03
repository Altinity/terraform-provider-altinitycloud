---
page_title: "altinitycloud_env_azure Resource - terraform-provider-altinitycloud"
subcategory: ""
description: |-
  Bring Your Own Cloud (BYOC) Azure environment resource.
---

# altinitycloud_env_azure (Resource)

> For a detailed guide on provisioning an Azure environment using Terraform, check our official [documentation](https://docs.altinity.com/altinitycloudanywhere/bring-your-own-cloud-byoc/aks-remote-provisioning/#using-terraform).

Bring Your Own Cloud (BYOC) Azure environment resource.

### Cloud Connect Setup

Azure environments require the Altinity.Cloud service principal to have `Owner` role access on your Azure subscription. The examples below use the `azuread_service_principal` and `azurerm_role_assignment` resources to look up the Altinity.Cloud service principal and grant the required permissions.

## Example Usage

### Azure environment with public Load Balancer:
```terraform
provider "azurerm" {
  skip_provider_registration = true
  features {}
}

locals {
  # Replace these values with your own Azure tenant and subscription IDs
  tenant_id       = "f3c1e3cb-3d92-4315-b98c-0a66676da2e8"
  subscription_id = "3f919947-3102-4210-82ee-4d2ca69f2a01"
  zones           = ["eastus-1", "eastus-2"]
}

data "azuread_client_config" "current" {}

data "azuread_service_principal" "altinity_cloud" {
  # Do not change this client_id
  client_id = "8ce5881c-ff0f-47f7-b391-931fbac6cd4b"
}

resource "random_uuid" "azurerm_role_assignment_altinity_cloud" {}

resource "azurerm_role_assignment" "altinity_cloud" {
  name                 = random_uuid.azurerm_role_assignment_altinity_cloud.id
  scope                = "/subscriptions/${local.subscription_id}"
  role_definition_name = "Owner"
  principal_id         = data.azuread_service_principal.altinity_cloud.object_id
}

resource "altinitycloud_env_azure" "azure" {
  name            = "acme-staging"
  cidr            = "10.136.0.0/21"
  region          = "eastus"
  zones           = local.zones
  tenant_id       = local.tenant_id
  subscription_id = local.subscription_id

  load_balancers = {
    public = {
      enabled          = true
      source_ip_ranges = ["0.0.0.0/0"]
    }
  }

  node_groups = [{
    node_type         = "Standard_B2s_v2"
    capacity_per_zone = 3
    zones             = local.zones
    reservations      = ["CLICKHOUSE", "ZOOKEEPER", "SYSTEM"]
  }]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_azure_status" "this" {
  name                           = altinitycloud_env_azure.this.name
  wait_for_applied_spec_revision = altinitycloud_env_azure.this.spec_revision
}
```

### Azure environment with Datadog monitoring:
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

provider "azurerm" {
  skip_provider_registration = true
  features {}
}

locals {
  # Replace these values with your own Azure tenant and subscription IDs
  tenant_id       = "f3c1e3cb-3d92-4315-b98c-0a66676da2e8"
  subscription_id = "3f919947-3102-4210-82ee-4d2ca69f2a01"
  zones           = ["eastus-1", "eastus-2"]
}

data "azuread_service_principal" "altinity_cloud" {
  # Do not change this client_id
  client_id = "8ce5881c-ff0f-47f7-b391-931fbac6cd4b"
}

resource "random_uuid" "azurerm_role_assignment_altinity_cloud" {}

resource "azurerm_role_assignment" "altinity_cloud" {
  name                 = random_uuid.azurerm_role_assignment_altinity_cloud.id
  scope                = "/subscriptions/${local.subscription_id}"
  role_definition_name = "Owner"
  principal_id         = data.azuread_service_principal.altinity_cloud.object_id
}

resource "altinitycloud_env_azure" "this" {
  name            = altinitycloud_env_certificate.this.env_name
  cidr            = "10.136.0.0/21"
  region          = "eastus"
  zones           = local.zones
  tenant_id       = local.tenant_id
  subscription_id = local.subscription_id

  load_balancers = {
    public = {
      enabled          = true
      source_ip_ranges = ["0.0.0.0/0"]
    }
  }

  node_groups = [{
    node_type         = "Standard_B2s_v2"
    capacity_per_zone = 3
    zones             = local.zones
    reservations      = ["CLICKHOUSE", "ZOOKEEPER", "SYSTEM"]
  }]

  datadog = {
    enabled         = true
    enc_api_key     = altinitycloud_env_secret.datadog.secret_value
    domain          = "datadoghq.com"
    logs_enabled    = true
    metrics_enabled = true
  }
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_azure_status" "this" {
  name                           = altinitycloud_env_azure.this.name
  wait_for_applied_spec_revision = altinitycloud_env_azure.this.spec_revision
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `cidr` (String) VPC CIDR block from the private IPv4 address ranges as specified in RFC 1918 (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16). At least /21 required. **[IMMUTABLE]**

		Examples:
		- "10.136.0.0/21"
		- "172.20.0.0/21"
- `name` (String) A globally-unique environment identifier. **[IMMUTABLE]**

		- All environment names must start with your account name as prefix.
		- ⚠️ Changing environment name after creation will force a resource replacement.

		Examples:
		- "acme-staging" (where "acme" is your account name)
- `node_groups` (Attributes List) List of node groups. At least one required. (see [below for nested schema](#nestedatt--node_groups))
- `region` (String) Azure region ([docs](https://azure.microsoft.com/en-us/explore/global-infrastructure/geographies/#overview)). **[IMMUTABLE]**

		Examples:
		- "eastus"
		- "westus"
- `subscription_id` (String) ID linking the environment to a specific Azure subscription for resource management. **[IMMUTABLE]**
- `tenant_id` (String) ID of the Azure Active Directory tenant for user identity and access management. **[IMMUTABLE]**

### Optional

- `aks_sku_tier` (String) AKS SKU tier: `FREE` (default) or `PREMIUM`.
- `aks_support_policy` (String) AKS Kubernetes support policy: `STANDARD` (default) or `EXTENDED`. `EXTENDED` requires `aks_sku_tier = "PREMIUM"`.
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
- `datadog` (Attributes) Datadog agent configuration. (see [below for nested schema](#nestedatt--datadog))
- `force_destroy` (Boolean) Locks the environment for accidental deletion when running `terraform destroy` command. Your environment will be deleted, only when setting this parameter to `true`. Once this parameter is set to `true`, there must be a successful `terraform apply` run (before running the `terraform destroy`) to update this value in the state. Without a successful `terraform apply` after this parameter is set, this flag will have no effect. (default `false`)
- `force_destroy_clusters` (Boolean) By default, the destroy operation will not delete any provisioned clusters and the deletion will fail until the clusters get removed. Set to `true` to remove all provisioned clusters as part of the environment deletion process.
- `load_balancers` (Attributes) Load balancers configuration. (see [below for nested schema](#nestedatt--load_balancers))
- `load_balancing_strategy` (String) Load balancing strategy for the environment.

		Possible Values:
		- "ROUND_ROBIN": load balance traffic across all zones in round-robin fashion (default)
		- "ZONE_BEST_EFFORT": keep traffic within same zone
- `maintenance_windows` (Attributes List) List of maintenance windows during which automatic maintenance is permitted. By default updates are applied as soon as they are available. (see [below for nested schema](#nestedatt--maintenance_windows))
- `metrics_endpoint` (Attributes) Metrics endpoint configuration. (see [below for nested schema](#nestedatt--metrics_endpoint))
- `mfa` (Boolean) `true` requires MFA confirmation for destructive operations on the environment (default `true`). Can be enabled on an existing environment, but cannot be disabled once enabled.
- `private_link_service` (Attributes) Azure Private Link service configuration. (see [below for nested schema](#nestedatt--private_link_service))
- `skip_deprovision_on_destroy` (Boolean) Set to `true` will delete without waiting for environment deprovisioning. Use this with precaution, it may end up with dangling resources in your cloud provider (default `false`).
- `tags` (Attributes List) Tags to apply to Azure resources. (see [below for nested schema](#nestedatt--tags))
- `timeouts` (Block, Optional) (see [below for nested schema](#nestedblock--timeouts))
- `zones` (List of String) Explicit list of Azure availability zones. At least 2 required. ⚠️ Existing zones cannot be removed or replaced once added; only new zones may be appended.

		Examples:
		- ["eastus-1", "eastus-2"]

### Read-Only

- `id` (String) ID of the environment (automatically generated based on the name)
- `spec_revision` (Number) Spec revision

<a id="nestedatt--node_groups"></a>
### Nested Schema for `node_groups`

Required:

- `capacity_per_zone` (Number) Maximum number of instances per availability zone.
- `node_type` (String) VM size ([docs](https://learn.microsoft.com/en-us/azure/virtual-machines/sizes/overview)).

		Examples:
		- "Standard_B2s_v2"
- `reservations` (Set of String) Types of workload that are allowed to be scheduled onto the nodes that belong to this group.

		Possible values:
		- "SYSTEM" (at least one node group must include a SYSTEM reservation)
		- "CLICKHOUSE"
		- "ZOOKEEPER" (hosts the environment coordination service, which can be either ZooKeeper or ClickHouse Keeper; the engine is chosen by Altinity.Cloud, not by this value)

Optional:

- `name` (String) Unique (among environment node groups) node group identifier.
- `zones` (List of String) Availability zones. Check possible available zones in your cloud provider documentation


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


<a id="nestedatt--private_link_service"></a>
### Nested Schema for `private_link_service`

Optional:

- `allowed_subscriptions` (List of String) Lists subscription IDs permitted for Private Link access, securing service connections.


<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `key` (String) Name of the key
- `value` (String) Value of the key


<a id="nestedblock--timeouts"></a>
### Nested Schema for `timeouts`

Optional:

- `delete` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours). Setting a timeout for a Delete operation is only applicable if changes are saved into state before the destroy operation occurs.

## Deprovision / Destroy

By default, environments are protected against accidental deletion. The following attributes control the destroy behavior:

- **`force_destroy`** - Must be set to `true` and applied **before** running `terraform destroy`. Acts as a safety lock to prevent accidental deletion. Without a successful `terraform apply` after setting this flag, `terraform destroy` will fail.

- **`force_destroy_clusters`** - Set to `true` to automatically delete all provisioned clusters during the environment deletion. By default, `terraform destroy` will fail if there are active clusters in the environment.

- **`skip_deprovision_on_destroy`** - Set to `true` to skip the cloud resource cleanup and delete the environment record immediately. Common use cases: when the environment was created with an immutable misconfiguration (e.g., wrong region or CIDR) and no cloud infrastructure was actually provisioned, or when you prefer to manually clean up the cloud resources created by the environment (not recommended). **Use with caution**: if cloud resources were provisioned, they will be left behind (VNets, subnets, etc.) and must be cleaned up manually.

- **`allow_delete_while_disconnected`** - Set to `true` to allow deletion when the environment is in a `DISCONNECTED` state. This is commonly needed together with `skip_deprovision_on_destroy` when no infrastructure was created due to a configuration error (e.g., Azure subscription mismatch). In that scenario the environment never connects, and without this flag the destroy will always time out.

### Typical destroy workflow

1. Set `force_destroy = true` (and optionally `force_destroy_clusters = true`) in your configuration.
2. Run `terraform apply` to update the state.
3. Run `terraform destroy`.

```hcl
resource "altinitycloud_env_azure" "this" {
  # ... other configuration ...

  force_destroy          = true
  force_destroy_clusters = true
}
```
## Import

Import is supported using the following syntax:

```shell
terraform import altinitycloud_env_azure.this "replace-with-environment-name"
```
