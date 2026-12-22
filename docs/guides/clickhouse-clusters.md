---
page_title: "ClickHouse clusters"
subcategory: ""
description: |-
  Provision ClickHouse clusters and Keepers inside an Altinity.Cloud environment.
---

# ClickHouse clusters

ClickHouse clusters and Keepers are not standalone resources. They are nested maps on the environment resource, `clickhouse_clusters` and `clickhouse_keepers`, keyed by name. Adding a key creates the entry, editing it updates the entry, and removing the key deletes it along with its data, which the plan only allows with `allow_clickhouse_data_loss = true` (see [Changes that delete data](#changes-that-delete-data)). Users, profiles, quotas and extra disks inside a cluster are keyed by name the same way, so the plan always shows exactly which entry changes.

~> **Note:** `altinitycloud_env_aws`, `altinitycloud_env_aws_hosted`, `altinitycloud_env_gcp` and `altinitycloud_env_gcp_hosted` support `clickhouse_clusters` and `clickhouse_keepers` today. Other environment types will follow. The examples in this guide use `altinitycloud_env_aws`. `altinitycloud_env_aws_hosted` takes the same configuration, except that clusters and Keepers take `zone_ids` (e.g. `use1-az1`) instead of `zones`, like the environment itself. `altinitycloud_env_gcp` and `altinitycloud_env_gcp_hosted` take the same configuration, except that their disks only have `size_in_gib` (no `iops` or `throughput_in_mibps`).

How the pieces fit together:

- The environment provides **node groups**. Each node group has `reservations` that say what it may run.
- A Keeper needs a node group with a `ZOOKEEPER` reservation with the same `node_type` as the Keeper.
- A cluster needs a node group with a `CLICKHOUSE` reservation with the same `node_type` as the cluster.
- Every cluster needs a Keeper, even with a single replica. Set its `keeper` to the name of an entry in `clickhouse_keepers`, or of a Keeper that already exists in the environment.

For the complete attribute reference, see `clickhouse_clusters` and `clickhouse_keepers` in the [`altinitycloud_env_aws`](../resources/env_aws#nestedatt--clickhouse_clusters), [`altinitycloud_env_aws_hosted`](../resources/env_aws_hosted#nestedatt--clickhouse_clusters), [`altinitycloud_env_gcp`](../resources/env_gcp#nestedatt--clickhouse_clusters) and [`altinitycloud_env_gcp_hosted`](../resources/env_gcp_hosted#nestedatt--clickhouse_clusters) docs.

## Prerequisites

- A working AWS environment. See [Basic environment](../resources/env_aws#basic-environment).
- An `altinitycloud_env_certificate` and an `altinitycloud_env_secret`. User password digests are encrypted with the environment certificate before they are sent.

## Minimal cluster

A cluster needs:

- its name, as the map key
- `node_type`
- `disk.size_in_gib`
- `keeper`, the name of its Keeper

Everything else has a default: 1 shard, 1 replica, the platform's current ClickHouse image, and the first three environment zones. The Keeper needs a name, a `node_type` and a disk size, and has a single node by default.

```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

locals {
  zones = ["us-east-1a", "us-east-1b"]
}

provider "aws" {
  region = "us-east-1"
}

module "altinitycloud_connect_aws" {
  source = "altinity/connect-aws/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem
}

resource "altinitycloud_env_aws" "this" {
  name           = altinitycloud_env_certificate.this.env_name
  aws_account_id = "123456789012"
  region         = "us-east-1"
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
      node_type         = "t4g.large"
      capacity_per_zone = 10
      zones             = local.zones
      reservations      = ["SYSTEM", "ZOOKEEPER"]
    },
    {
      node_type         = "m6i.large"
      capacity_per_zone = 10
      zones             = local.zones
      reservations      = ["CLICKHOUSE"]
    }
  ]

  // Every cluster needs a Keeper; a single node, the default, is enough for a single replica.
  clickhouse_keepers = {
    keeper = {
      node_type = "t4g.large" // must match the node_type of a node group with the ZOOKEEPER reservation
      disk = {
        size_in_gib = 30
      }
    }
  }

  // Single shard, single replica, default image. Add users to be able to connect.
  clickhouse_clusters = {
    hello = {
      node_type = "m6i.large" // must match the node_type of a node group with the CLICKHOUSE reservation
      keeper    = "keeper"    // must name one of clickhouse_keepers
      disk = {
        size_in_gib = 100
      }
    }
  }

  cloud_connect = true
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]
}

data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}
```

~> **Note:** No ClickHouse users are created by default, so nobody can log in to this cluster yet. Add a user, as shown below, to connect.

## Hello world

The minimal cluster plus a user you can connect with:

```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

// Altinity.Cloud requires 12+ characters but only ever receives the digest, so the length is checked here.
variable "admin_password" {
  type      = string
  sensitive = true

  validation {
    condition     = length(var.admin_password) >= 12
    error_message = "The password must be at least 12 characters long."
  }
}

resource "altinitycloud_env_secret" "admin_password" {
  pem   = altinitycloud_env_certificate.this.pem
  value = sha256(var.admin_password)
}

locals {
  zones = ["us-east-1a", "us-east-1b"]
}

provider "aws" {
  region = "us-east-1"
}

module "altinitycloud_connect_aws" {
  source = "altinity/connect-aws/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem
}

resource "altinitycloud_env_aws" "this" {
  name           = altinitycloud_env_certificate.this.env_name
  aws_account_id = "123456789012"
  region         = "us-east-1"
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
      node_type         = "t4g.large"
      capacity_per_zone = 10
      zones             = local.zones
      reservations      = ["SYSTEM", "ZOOKEEPER"]
    },
    {
      node_type         = "m6i.large"
      capacity_per_zone = 10
      zones             = local.zones
      reservations      = ["CLICKHOUSE"]
    }
  ]

  // Every cluster needs a Keeper; a single node, the default, is enough for a single replica.
  clickhouse_keepers = {
    keeper = {
      node_type = "t4g.large" // must match the node_type of a node group with the ZOOKEEPER reservation
      disk = {
        size_in_gib = 30
      }
    }
  }

  clickhouse_clusters = {
    hello = {
      node_type = "m6i.large" // must match the node_type of a node group with the CLICKHOUSE reservation
      keeper    = "keeper"    // must name one of clickhouse_keepers
      disk = {
        size_in_gib = 100
      }
      users = {
        admin = {
          password = {
            type      = "SHA256_HEX"
            enc_value = altinitycloud_env_secret.admin_password.secret_value
          }
        }
      }
    }
  }

  cloud_connect = true
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]
}

// Waits for the environment and cluster to be reconciled and reports provisioning errors.
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}

output "clickhouse_endpoint" {
  value = "https://hello.${altinitycloud_env_aws.this.name}.altinity.cloud:8443"
}
```

Things to note:

- The variable takes the real password. `sha256()` turns it into the SHA256 hex digest and `altinitycloud_env_secret` encrypts that, so the plain password is never written to the state or sent to the API. If you already have a digest, pass it to the secret's `value` directly.
- Altinity.Cloud requires passwords of at least 12 characters, but the API only receives the digest and cannot check it. The variable's `validation` block does, at plan time.
- Provisioning is asynchronous. `altinitycloud_env_aws_status` with `wait_for_applied_spec_revision` waits for the environment to be reconciled and surfaces provisioning errors. Without it, Terraform cannot detect failures.
- The cluster endpoint comes up shortly after the data source returns. See [Connect](#connect).

## Connect

With the public load balancer enabled, each cluster is reachable at `<cluster>.<env>.altinity.cloud`:

| Port | Protocol |
|------|----------|
| `8443` | HTTPS |
| `9440` | Native protocol over TLS |

```shell
clickhouse-client --host hello.acme-staging.altinity.cloud --port 9440 --secure --user admin --password '<password>'

curl --user 'admin:<password>' 'https://hello.acme-staging.altinity.cloud:8443/?query=SELECT+version()'
```

To limit who can connect, or to add hostnames, see [Connectivity](#connectivity).

To get the endpoint of every cluster in an environment, including ones Terraform does not manage, read them from the data source:

```terraform
data "altinitycloud_env_aws" "current" {
  name = "acme-staging"
}

output "clickhouse_endpoints" {
  value = {
    for name, cluster in data.altinitycloud_env_aws.current.clickhouse_clusters :
    name => "https://${name}.${data.altinitycloud_env_aws.current.name}.altinity.cloud:8443"
  }
}
```

## Day-2 operations

The snippets below show only the relevant fragment of the environment resource.

### Scale replicas and shards

Before going above one replica, grow the Keeper to 3 nodes so that it is not a single point of failure. See [Highly available Keeper](#highly-available-keeper).

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_clusters = {
    hello = {
      shards   = 2
      replicas = 3
      # ...
    }
  }
}
```

### Grow a disk

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_clusters = {
    hello = {
      # ...
      disk = {
        size_in_gib = 100
      }
    }
  }
}
```

~> **Note:** Disk size can only be increased, never decreased.

### Stop and start

Set `stopped = true` to keep a cluster stopped, and set it back to `false` to start it again. Keepers have the same attribute.

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_clusters = {
    hello = {
      stopped = true
      # ...
    }
  }
}
```

~> **Note:** The API refuses to stop a Keeper while a running cluster uses it. Stop the clusters that use it in the same apply or an earlier one.

### Backups

A new cluster gets the environment's default, which runs scheduled backups when the environment has usable backup storage. Set `backup.enabled` to turn them on or off:

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_clusters = {
    hello = {
      backup = {
        enabled = false
      }
      # ...
    }
  }
}
```

Leaving `backup` out keeps the cluster's current setting. The backup schedule and retention are managed in the Altinity Cloud Manager. On `env_aws`, where backups are stored is set separately, by the environment's `backups`.

### Connectivity

`connectivity` controls how clients reach the cluster:

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_clusters = {
    hello = {
      connectivity = {
        source_ip_ranges = ["203.0.113.0/24"]
        hostname_aliases = ["analytics"]
      }
      # ...
    }
  }
}
```

- `source_ip_ranges` lists the IPv4 addresses or CIDRs allowed to connect. It restricts public clients only: private (RFC 1918) addresses, the environment's VPC CIDR and Altinity management addresses are always allowed, so restrict private clients with the environment's own settings, such as `load_balancers.internal.source_ip_ranges` on `env_aws` and `env_gcp`. Connections must also pass the environment's load balancer `source_ip_ranges`.
- `hostname_aliases` lists extra names for the cluster. Each alias gets the same hostnames as the cluster name, such as `analytics.<env>.altinity.cloud`, so give names, not FQDNs: 2 to 30 characters each, at most 5 per cluster. An alias must not be the cluster's own name or share a hostname with another cluster.

New clusters allow any source address and have no aliases by default. On an existing or imported cluster, omitting `connectivity` or removing individual fields keeps their current values. To clear the cluster allowlist, set `source_ip_ranges = []`. To remove every alias, set `hostname_aliases = []`.

### Upgrade

Change `image`, tag included. When `image` is omitted, the platform picks a current image.

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_clusters = {
    hello = {
      image = "altinity/clickhouse-server:25.8.16.10002.altinitystable"
      # ...
    }
  }
}
```

### Add a user

`password.enc_value` is required when a user is created. The API never returns it, so Terraform keeps the value from your configuration and never refreshes it.

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_clusters = {
    hello = {
      # ...
      users = {
        admin = {
          # ...
        }
        reporting = {
          password = {
            type      = "SHA256_HEX"
            enc_value = altinitycloud_env_secret.reporting_password.secret_value
          }
        }
      }
    }
  }
}
```

Once the user exists, `password.enc_value` can be omitted to keep the current password.

### Rotate a password

Create a new `altinitycloud_env_secret` from the new digest and point the user's `enc_value` at it.

### Changes that delete data

The plan fails on these changes unless `allow_clickhouse_data_loss = true` is set on the environment:

- Removing a key from `clickhouse_clusters` or `clickhouse_keepers` deletes that cluster or Keeper and its data.
- Lowering a cluster's `shards` deletes the data on the removed shards.
- Removing a key from a cluster's `extra_disks` deletes the data on that disk.

While the flag is `true`, the plan still shows a warning for each of these changes. To allow them for one apply only, set the flag from a variable and pass `-var allow_clickhouse_data_loss=true` to that apply:

```terraform
variable "allow_clickhouse_data_loss" {
  type    = bool
  default = false
}

resource "altinitycloud_env_aws" "this" {
  # ...
  allow_clickhouse_data_loss = var.allow_clickhouse_data_loss
}
```

The flag does not affect `terraform destroy`. See [Destroy](#destroy).

An apply that changes clusters or Keepers fails if the environment changed after Terraform last read it, for example through the console while a saved plan waited to be applied. The change could otherwise undo or delete what changed without the plan showing it. Plan again to check the changes against the current environment.

~> **Warning:** Changing a cluster's, Keeper's or extra disk's key is **not** a rename. The old entry is deleted along with its data and a new, empty one is created.

~> **Warning:** `zones` is immutable on both clusters and Keepers.

~> **Warning:** A Keeper ensemble of 3 cannot be shrunk back to a single node.

## Ownership and import

Terraform only manages the clusters and Keepers declared in the configuration:

- Clusters and Keepers created elsewhere are left alone.
- Declaring a name that already exists in the environment is rejected rather than overwritten.
- To bring existing clusters and Keepers under Terraform, for example ones created through the API or ones whose state was lost, list them in the import ID:

```shell
terraform import altinitycloud_env_aws.this "<env>:clusters=<name>,<name>;keepers=<name>"
```

The same ID works in an `import` block.

- An environment name on its own imports no clusters or Keepers.
- Only the listed entries are imported. The rest stay unmanaged.
- The import fails if the environment has no cluster or Keeper with a listed name.
- The API never returns user passwords, so the first apply after the import sends the passwords in your configuration again.
- To take over more entries later, run `terraform state rm` on the environment, then import it again with an ID that lists every cluster and Keeper Terraform should manage, including the ones it already did.

After the import, make your configuration match what was imported and run `terraform plan` to review any differences.

The `altinitycloud_env_aws` data source lists every cluster and Keeper the API exposes, including the ones Terraform does not manage.

~> **Note:** The API does not expose clusters launched from ACM, the Keepers they use, or swarm clusters. Terraform cannot list, import or change them, and declaring one of their names fails at apply time instead of at plan time.

Inside a cluster Terraform manages, the configuration is authoritative: users, profiles, quotas and server settings changed elsewhere, for example a user added through the API, show up as drift in the next plan and are reverted on apply. Add them to the configuration to keep them.

## Advanced configuration

### Highly available Keeper

A Keeper has either 1 node or 3 for a highly available ensemble. A single node is a single point of failure: replicated tables are read-only while it is down. Use 3 nodes for clusters with more than one replica.

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_keepers = {
    keeper = {
      node_type = "t4g.large"
      replicas  = 3
      disk = {
        size_in_gib = 30
      }
    }
  }
  clickhouse_clusters = {
    hello = {
      replicas = 2
      keeper   = "keeper"
      # ...
    }
  }
}
```

A cluster's `keeper` cannot be removed. A Keeper can only be removed from `clickhouse_keepers` once no cluster uses it, for example when its clusters are removed in the same apply.

### Extra disks and disk performance

`extra_disks` adds data volumes to the default ClickHouse storage policy. Each replica receives one volume per entry, and ClickHouse balances new data across the main and extra volumes with the `least_used` strategy.

- At most 8 extra disks.
- The key is at most 16 characters, must start with `disk`, and cannot be changed in place.
- A volume named `diskN`, where `N` is a positive integer, is mounted at `/var/lib/clickhouseN`.

`iops` and `throughput_in_mibps` are honored only by storage classes that support them (`iops`: gp3 and io2; `throughput_in_mibps`: gp3).

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_clusters = {
    analytics = {
      # ...
      disk = {
        size_in_gib         = 100
        iops                = 6000
        throughput_in_mibps = 250
      }
      extra_disks = {
        disk1 = {
          size_in_gib = 500
        }
      }
    }
  }
}
```

### Server settings

Server-level settings applied to every node, as a map of setting name to value. See the [ClickHouse server settings reference](https://clickhouse.com/docs/reference/settings/server-settings/settings).

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_clusters = {
    analytics = {
      # ...
      server_settings = {
        max_concurrent_queries = "200"
      }
    }
  }
}
```

### Profiles and quotas

Profiles apply session-level settings (see the [session settings reference](https://clickhouse.com/docs/reference/settings/session-settings)). Quotas limit resource usage over an interval; exactly one interval is currently supported. Users reference them by key with `profile` and `quota`.

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_clusters = {
    analytics = {
      # ...
      profiles = {
        limited = {
          settings = {
            max_execution_time = "30"
          }
        }
      }
      quotas = {
        hourly = {
          intervals = [
            {
              duration = 3600
              queries  = 1000
            }
          ]
        }
      }
      users = {
        app = {
          profile = "limited"
          quota   = "hourly"
          # ...
        }
      }
    }
  }
}
```

### User permissions

By default a user has access to all databases. Narrow it with `databases`, or use `grants` for fine-grained control:

```terraform
users = {
  app = {
    databases = ["analytics"]
    # ...
  }
  readonly = {
    grants = ["GRANT SELECT ON analytics.*"]
    # ...
  }
}
```

`grants` cannot be combined with `databases`, `access_management`, `named_collection_control` or `show_named_collections_secrets`.

The user names `grafana`, `datadog`, `default`, `clickhouse_operator`, `swarm_access` and `altinity_cloud_backup` are reserved for platform users and are rejected.

### Multiple clusters sharing a Keeper

Several clusters can point at the same Keeper by name:

```terraform
resource "altinitycloud_env_aws" "this" {
  # ...
  clickhouse_keepers = {
    keeper = {
      node_type = "t4g.large"
      replicas  = 3
      # ...
    }
  }
  clickhouse_clusters = {
    analytics = {
      keeper = "keeper"
      # ...
    }
    events = {
      keeper = "keeper"
      # ...
    }
  }
}
```

## Full example

A highly available Keeper and a replicated cluster with an extra disk, server settings, two users, a profile and a quota:

```terraform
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

variable "readonly_password" {
  type      = string
  sensitive = true

  validation {
    condition     = length(var.readonly_password) >= 12
    error_message = "The password must be at least 12 characters long."
  }
}

resource "altinitycloud_env_secret" "app_password" {
  pem   = altinitycloud_env_certificate.this.pem
  value = sha256(var.app_password)
}

resource "altinitycloud_env_secret" "readonly_password" {
  pem   = altinitycloud_env_certificate.this.pem
  value = sha256(var.readonly_password)
}

locals {
  zones = ["us-east-1a", "us-east-1b"]
}

provider "aws" {
  region = "us-east-1"
}

module "altinitycloud_connect_aws" {
  source = "altinity/connect-aws/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem
}

resource "altinitycloud_env_aws" "this" {
  name           = altinitycloud_env_certificate.this.env_name
  aws_account_id = "123456789012"
  region         = "us-east-1"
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
      node_type         = "t4g.large"
      capacity_per_zone = 10
      zones             = local.zones
      reservations      = ["SYSTEM", "ZOOKEEPER"]
    },
    {
      node_type         = "m6i.large"
      capacity_per_zone = 10
      zones             = local.zones
      reservations      = ["CLICKHOUSE"]
    }
  ]

  // Keyed by name: renaming a key deletes that cluster or Keeper and creates a new, empty one.
  clickhouse_keepers = {
    keeper = {
      node_type = "t4g.large"
      zones     = local.zones
      replicas  = 3
      disk = {
        size_in_gib = 30
      }
    }
  }

  clickhouse_clusters = {
    analytics = {
      image     = "altinity/clickhouse-server:24.8.14.10459.altinitystable" // omit to get the platform default
      node_type = "m6i.large"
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
      // Public clients outside these ranges are refused; private addresses are always allowed.
      // Each alias gets the same hostnames as the cluster name.
      connectivity = {
        source_ip_ranges = ["203.0.113.0/24"]
        hostname_aliases = ["reports"]
      }
      server_settings = {
        max_concurrent_queries = "200"
      }
      users = {
        app = {
          profile   = "app"
          quota     = "app"
          databases = ["analytics"]
          password = {
            type      = "SHA256_HEX"
            enc_value = altinitycloud_env_secret.app_password.secret_value
          }
        }
        // "grants" cannot be combined with "databases" or the access flags.
        readonly = {
          grants = ["GRANT SELECT ON analytics.*"]
          password = {
            type      = "SHA256_HEX"
            enc_value = altinitycloud_env_secret.readonly_password.secret_value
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
      quotas = {
        app = {
          intervals = [
            {
              duration = 3600
              queries  = 1000
            }
          ]
        }
      }
    }
  }

  cloud_connect = true
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
// Cluster endpoints (https://<cluster>.<env>.altinity.cloud:8443) come up shortly after it returns.
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}
```

## Destroy

Destroying the environment follows the usual flow described in [Deprovision / Destroy](../resources/env_aws#deprovision--destroy). By default `terraform destroy` fails while clusters are still running; set `force_destroy_clusters = true` (together with `force_destroy = true`) and apply before destroying to delete them with the environment.
