---
page_title: "altinitycloud_env_aws Resource - terraform-provider-altinitycloud"
subcategory: ""
description: |-
  Bring Your Own Cloud (BYOC) AWS environment resource.
---

# altinitycloud_env_aws (Resource)

> For a detailed guide on provisioning an AWS environment using Terraform, check our official [documentation](https://docs.altinity.com/altinitycloudanywhere/bring-your-own-cloud-byoc/aws-remote-provisioning/#method-1-using-our-terraform-module).

Bring Your Own Cloud (BYOC) AWS environment resource.

### Cloud Connect Module

AWS environments require the [terraform-altinitycloud-connect-aws](https://github.com/altinity/terraform-altinitycloud-connect-aws) module to establish connectivity between your AWS account and Altinity.Cloud. This module provisions the necessary IAM roles, policies, and networking resources that allow Altinity.Cloud to manage infrastructure in your account. Add `depends_on` to the environment resource to ensure proper ordering during creation and destruction.

## Example Usage

### Basic environment

Start here: an environment with a public load balancer and no ClickHouse clusters yet.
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
  cloud_connect = true
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}
```

### ClickHouse clusters

Clusters and Keepers are declared inside the environment with `clickhouse_clusters` and `clickhouse_keepers`, maps keyed by name. A cluster only needs its key, a `node_type` and a disk size; everything else has a default. See the [ClickHouse clusters guide](../guides/clickhouse-clusters) for users, replication, day-2 operations, import and advanced configuration.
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

  // Single shard, single replica, default image. Add users to be able to connect.
  clickhouse_clusters = {
    hello = {
      node_type = "m6i.large" // must match the node_type of a node group with the CLICKHOUSE reservation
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

### Networking

#### VPC Endpoint
```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

provider "aws" {
  region = "us-east-1"
}

locals {
  account_id = "123456789012"
  zones      = ["us-east-1a", "us-east-1b"]
}

module "altinitycloud_connect_aws" {
  source = "altinity/connect-aws/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem
}

resource "altinitycloud_env_aws" "this" {
  name           = altinitycloud_env_certificate.this.env_name
  aws_account_id = local.account_id
  region         = "us-east-1"
  zones          = local.zones
  cidr           = "10.67.0.0/21"
  load_balancers = {
    internal = {
      enabled = true
      endpoint_service_allowed_principals = [
        "arn:aws:iam::${local.account_id}:root"
      ]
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
  cloud_connect = true
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}

# https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/vpc_endpoint.html
# Use this value as `service_name` in the `aws_vpc_endpoint` resource to create the VPC Endpoint
output "vpc_endpoint_service_name" {
  value = data.altinitycloud_env_aws_status.this.load_balancers.internal.endpoint_service_name
}
```

#### VPC peering
```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

locals {
  aws_account_id = "123456789012"
  region         = "us-east-1"
  zones          = ["us-east-1a", "us-east-1b"]
}

provider "aws" {
  region = local.region
}

module "altinitycloud_connect_aws" {
  source = "altinity/connect-aws/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem
}

resource "altinitycloud_env_aws" "this" {
  name           = altinitycloud_env_certificate.this.env_name
  aws_account_id = local.aws_account_id
  region         = local.region
  zones          = local.zones
  cidr           = "10.67.0.0/21"
  load_balancers = {
    internal = {
      enabled = true
    }
  }
  peering_connections = [
    {
      aws_account_id = local.aws_account_id # This only required if the VPC is it not in the same account as the environment.
      vpc_id         = "vpc-xyz"
    }
  ]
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
  cloud_connect = true
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}

# https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/vpc_peering_connection_accepter
# Use this value as `vpc_peering_connection_id` in the `aws_vpc_peering_connection_accepter` resource to accept the peering connection.
output "peering_connection_id" {
  value = data.altinitycloud_env_aws_status.this.peering_connections[0].id
}
```

### Security and access

#### Permission boundaries
```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

locals {
  aws_account_id = "123456789012"
  region         = "us-east-1"
  zones          = ["us-east-1a", "us-east-1b"]
}

provider "aws" {
  region = local.region
}

module "altinitycloud_connect_aws" {
  source = "altinity/connect-aws/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem

  // This will setup permissions boundary policy and resource prefix on cloud-connect module
  enable_permissions_boundary = true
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
  cloud_connect = true
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]

  // 🚨 These are generated by the altinitycloud_connect_aws module and should not be modified.
  // Both are immutable fields, changing them will require destroy and re-creation of the environment.
  permissions_boundary_policy_arn = module.altinitycloud_connect_aws.permissions_boundary_policy_arn
  resource_prefix                 = module.altinitycloud_connect_aws.resource_prefix
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}
```

#### Customer-managed KMS keys
```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

locals {
  aws_account_id = "123456789012"
  region         = "us-east-1"
  zones          = ["us-east-1a", "us-east-1b"]

  // Altinity's PRODUCTION AWS Organization ID. Dev/staging use a different org
  // — the env's "Encryption" page in the console renders whichever applies.
  altinity_org_id = "o-u95tkx5okz"
}

provider "aws" {
  region = local.region
}

data "aws_caller_identity" "current" {}

module "altinitycloud_connect_aws" {
  source = "altinity/connect-aws/altinitycloud"
  pem    = altinitycloud_env_certificate.this.pem

  // This creates the permissions boundary and exposes a stable resource prefix
  // before the env exists so the KMS key policy can target env IAM roles.
  enable_permissions_boundary = true
}

// Customer-managed KMS key (SaaS form). Encrypts the env's EBS volumes, EKS
// root volumes, and all reconciler-created S3 buckets.
resource "aws_kms_key" "altinity_env" {
  description             = "Altinity ${module.altinitycloud_connect_aws.resource_prefix} environment encryption key"
  deletion_window_in_days = 30
  enable_key_rotation     = true

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        // Lets this env's reconciler roles use the key and create grants on it.
        // Scoped by org ID (must be inside Altinity's AWS org) AND by the env's
        // role-name prefix (account wildcarded — you never need to know which
        // Altinity infra account the env lands in).
        Sid       = "AllowEnvRoles"
        Effect    = "Allow"
        Principal = { AWS = "*" }
        Action = [
          "kms:Encrypt",
          "kms:Decrypt",
          "kms:ReEncrypt*",
          "kms:GenerateDataKey*",
          "kms:DescribeKey",
          "kms:CreateGrant",
          "kms:ListGrants",
          "kms:RevokeGrant",
        ]
        Resource = "*"
        Condition = {
          StringEquals = { "aws:PrincipalOrgID" = local.altinity_org_id }
          ArnLike      = { "aws:PrincipalArn" = "arn:aws:iam::*:role/${module.altinitycloud_connect_aws.resource_prefix}-*" }
        }
      },
      {
        // Admin statement you author for yourself. AWS rejects a key policy
        // with no admin (lockout check), so this is required.
        Sid       = "KMSAdmins"
        Effect    = "Allow"
        Principal = { AWS = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:root" }
        Action    = "kms:*"
        Resource  = "*"
      },
    ]
  })
}

resource "altinitycloud_env_aws" "this" {
  name           = altinitycloud_env_certificate.this.env_name
  aws_account_id = local.aws_account_id
  region         = local.region
  zones          = local.zones
  cidr           = "10.67.0.0/21"

  // 🚨 These are generated by the altinitycloud_connect_aws module and should
  // not be modified. Both are immutable and changing them requires recreation.
  resource_prefix                 = module.altinitycloud_connect_aws.resource_prefix
  permissions_boundary_policy_arn = module.altinitycloud_connect_aws.permissions_boundary_policy_arn

  // Env-level customer-managed KMS key: encrypts all Altinity-provisioned
  // data buckets and EBS volumes. Immutable — set at creation only.
  kms_key_arn = aws_kms_key.altinity_env.arn

  // Per-bucket key: grants the ClickHouse IRSA role decrypt/encrypt on the
  // listed external bucket so SSE-KMS objects can be read/written. Mutable.
  external_buckets = [
    {
      name        = "my-external-bucket"
      kms_key_arn = "arn:aws:kms:us-east-1:123456789012:key/66666666-7777-8888-9999-000000000000"
    }
  ]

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
  cloud_connect = true
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}
```

#### EKS access entries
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

  // IAM principals from your own account that can reach the EKS Kubernetes API.
  // The list is authoritative: entries removed here are revoked on the next apply.
  eks_access_entries = [
    {
      principal_arn = "arn:aws:iam::123456789012:role/platform-admin"
      access_level  = "ADMIN"
    },
    {
      principal_arn = "arn:aws:iam::123456789012:role/platform-oncall"
      access_level  = "READ_WRITE"
    },
    {
      principal_arn = "arn:aws:iam::123456789012:user/auditor"
      access_level  = "READ_ONLY"
    }
  ]

  cloud_connect = true
  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}
```

### Storage and integrations

#### External S3 buckets (with permissions boundary)
```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

locals {
  aws_account_id = "123456789012"
  region         = "us-east-1"
  zones          = ["us-east-1a", "us-east-1b"]

  // S3 buckets outside the environment that ClickHouse should be able to read
  // (e.g. a data lake or an external S3 disk, possibly living in another AWS account).
  // Defined once and referenced in BOTH blocks below so the two lists never drift apart.
  external_buckets = ["acme-data-lake", "acme-clickhouse-s3-disk"]
}

provider "aws" {
  region = local.region
}

module "altinitycloud_connect_aws" {
  source  = "altinity/connect-aws/altinitycloud"
  version = "~> 0.3" // external_buckets support in the permissions boundary requires >= 0.1.12

  pem = altinitycloud_env_certificate.this.pem

  // This will setup permissions boundary policy and resource prefix on cloud-connect module
  enable_permissions_boundary = true

  // 🔑 Required when enable_permissions_boundary = true. The permissions boundary
  //    is a hard ceiling on the IAM roles created for the environment: if a bucket
  //    is not listed here, the ClickHouse role is blocked from it (AccessDenied on
  //    s3:ListBucket) even when the bucket policy on the other account already
  //    grants access.
  external_buckets = local.external_buckets
}

resource "altinitycloud_env_aws" "this" {
  name           = altinitycloud_env_certificate.this.env_name
  aws_account_id = local.aws_account_id
  region         = local.region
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
  cloud_connect = true

  // 🔑 Registers the buckets with the Altinity control plane so the environment
  //    recognizes them. Must reference the SAME buckets passed to the
  //    altinitycloud_connect_aws module above — both sides are required.
  external_buckets = [for bucket in local.external_buckets : { name = bucket }]

  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]

  // 🚨 These are generated by the altinitycloud_connect_aws module and should not be modified.
  // Both are immutable fields, changing them will require destroy and re-creation of the environment.
  permissions_boundary_policy_arn = module.altinitycloud_connect_aws.permissions_boundary_policy_arn
  resource_prefix                 = module.altinitycloud_connect_aws.resource_prefix
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}
```

#### External S3 buckets (without permissions boundary)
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
  cloud_connect = true

  // Without a permissions boundary, declaring the buckets here is enough: the
  // environment's IAM roles are granted access to them directly. No matching
  // external_buckets configuration is needed in the altinitycloud_connect_aws module.
  external_buckets = [
    { name = "acme-data-lake" },
    { name = "acme-clickhouse-s3-disk" },
  ]

  depends_on = [
    // "depends_on" is here to enforce "this resource, then altinitycloud_connect_aws" order on destroy.
    module.altinitycloud_connect_aws
  ]
}

// ⚠️ Environment provisioning is asynchronous.
// Without this data source, Terraform cannot detect provisioning failures.
// This data source waits until the environment is fully reconciled and reports errors.
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}
```

#### Iceberg catalogs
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
  iceberg = {
    catalogs = [
      {
        name = "my-catalog"
        type = "S3"
      },
      {
        type                     = "S3_TABLE"
        anonymous_access_enabled = true
        maintenance = {
          enabled = true
        }
        watches = [
          {
            table                            = "my_database.my_table"
            paths_relative_to_table_location = ["data/"]
          }
        ]
      }
    ]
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
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}
```

#### Datadog monitoring
```terraform
resource "altinitycloud_env_certificate" "this" {
  env_name = "acme-staging"
}

variable "datadog_api_key" {
  type      = string
  sensitive = true
}

// The Datadog API key is stored encrypted via the secret resource
resource "altinitycloud_env_secret" "datadog" {
  pem   = altinitycloud_env_certificate.this.pem
  value = var.datadog_api_key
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
  datadog = {
    enabled         = true
    enc_api_key     = altinitycloud_env_secret.datadog.secret_value
    domain          = "datadoghq.com"
    logs_enabled    = true
    metrics_enabled = true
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
data "altinitycloud_env_aws_status" "this" {
  name                           = altinitycloud_env_aws.this.name
  wait_for_applied_spec_revision = altinitycloud_env_aws.this.spec_revision
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `aws_account_id` (String) ID of the AWS account ([docs](https://docs.aws.amazon.com/IAM/latest/UserGuide/console_account-alias.html#ViewYourAWSId)) in which to provision AWS resources. **[IMMUTABLE]**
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
- `region` (String) AWS region ([docs](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.RegionsAndAvailabilityZones.html#Concepts.RegionsAndAvailabilityZones.Regions)). **[IMMUTABLE]**

		Examples:
		- "us-east-1"
		- "sa-east-1"

### Optional

- `allow_clickhouse_data_loss` (Boolean) Set to `true` to allow an update that deletes ClickHouse data: removing an entry from `clickhouse_clusters` or `clickhouse_keepers`, lowering a cluster's `shards`, or removing a key from its `extra_disks` (renaming a key removes the old disk). Without it, such a plan fails. While `true`, the plan still warns about each of these changes. It does not affect `terraform destroy`, see `force_destroy_clusters` (default `false`).
- `allow_delete_while_disconnected` (Boolean) Set to `true` to allow deletion of the environment while it is disconnected from the cloud connect. If the the environment is not connected during the deletion process you will end up in a delete timeout (default `false`).
- `assumable_roles` (Attributes Set) IAM roles that ClickHouse workloads can assume. (see [below for nested schema](#nestedatt--assumable_roles))
- `backups` (Attributes) Configuration for backup storage. Whether each ClickHouse cluster runs backups is set separately, by its `backup.enabled` in `clickhouse_clusters`. (see [below for nested schema](#nestedatt--backups))
- `clickhouse_clusters` (Attributes Map) ClickHouse clusters managed by this resource, keyed by cluster name: 2-15 chars, lowercase alphanumerics and hyphens, starting and ending with an alphanumeric. Changing a key is not a rename: the old cluster is deleted along with its data and a new, empty one is created. Clusters created elsewhere are left alone, and declaring a name that already exists is rejected rather than overwritten; `terraform import` takes only the clusters and Keepers its ID lists (see Import). (see [below for nested schema](#nestedatt--clickhouse_clusters))
- `clickhouse_keepers` (Attributes Map) ClickHouse Keepers managed by this resource, keyed by Keeper name: 2-15 chars, lowercase alphanumerics and hyphens, starting and ending with an alphanumeric. Changing a key is not a rename: the old Keeper is deleted along with its data and a new, empty one is created. Keepers created elsewhere are left alone, and declaring a name that already exists is rejected rather than overwritten; `terraform import` takes only the clusters and Keepers its ID lists (see Import). (see [below for nested schema](#nestedatt--clickhouse_keepers))
- `cloud_connect` (Boolean) `true` indicates that cloud resources are to be managed via altinity/cloud-connect and `false` means direct management (default `true`). **[IMMUTABLE]**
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
- `eks_access_entries` (Attributes Set) IAM principals granted access to the environment's EKS API (Kubernetes API server). Up to 8 entries.

		The list is authoritative: updating it replaces the entries currently configured, and removing the attribute revokes every entry the provider manages.

		AWS rejects service-linked roles (`arn:aws:iam::123456789012:role/aws-service-role/...`) as EKS access entry principals. (see [below for nested schema](#nestedatt--eks_access_entries))
- `eks_logging` (Boolean) Enable/Disable EKS control plane logging to CloudWatch (default `false`).
- `endpoints` (Attributes List) AWS environment VPC endpoint configuration (see [below for nested schema](#nestedatt--endpoints))
- `external_buckets` (Attributes Set) List of external S3 buckets to allow access to.

		- Without a permissions boundary: listing the buckets here is enough, the environment's IAM roles are granted access to them.
		- With a permissions boundary (`enable_permissions_boundary = true` in the `altinitycloud_connect_aws` module): the same bucket names **must also** be passed to that module's `external_buckets` variable, otherwise the boundary caps the IAM roles and access is blocked (`AccessDenied` on `s3:ListBucket`) even when the bucket policy already grants it.

		See the "AWS environment with external S3 buckets" example. (see [below for nested schema](#nestedatt--external_buckets))
- `force_destroy` (Boolean) Locks the environment for accidental deletion when running `terraform destroy` command. Your environment will be deleted, only when setting this parameter to `true`. Once this parameter is set to `true`, there must be a successful `terraform apply` run (before running the `terraform destroy`) to update this value in the state. Without a successful `terraform apply` after this parameter is set, this flag will have no effect. (default `false`)
- `force_destroy_clusters` (Boolean) By default, the destroy operation will not delete any provisioned clusters and the deletion will fail until the clusters get removed. Set to `true` to remove all provisioned clusters as part of the environment deletion process.
- `iceberg` (Attributes) Iceberg configuration for Apache Iceberg table format support. (see [below for nested schema](#nestedatt--iceberg))
- `kms_key_arn` (String) ARN of the customer's KMS key for encrypting Altinity-provisioned data buckets and EBS volumes. **[IMMUTABLE]**
- `load_balancers` (Attributes) Load balancers configuration. (see [below for nested schema](#nestedatt--load_balancers))
- `load_balancing_strategy` (String) Load balancing strategy for the environment.

		Possible Values:
		- "ROUND_ROBIN": load balance traffic across all zones in round-robin fashion (default)
		- "ZONE_BEST_EFFORT": keep traffic within same zone
- `maintenance_windows` (Attributes List) List of maintenance windows during which automatic maintenance is permitted. By default updates are applied as soon as they are available. (see [below for nested schema](#nestedatt--maintenance_windows))
- `metrics_endpoint` (Attributes) Metrics endpoint configuration. (see [below for nested schema](#nestedatt--metrics_endpoint))
- `mfa` (Boolean) `true` requires MFA confirmation for destructive operations on the environment (default `true`). Can be enabled on an existing environment, but cannot be disabled once enabled.
- `nat` (Boolean) Enable AWS NAT Gateway. **[IMMUTABLE]**
- `peering_connections` (Attributes List) AWS environment VPC peering configuration. (see [below for nested schema](#nestedatt--peering_connections))
- `permissions_boundary_policy_arn` (String) Policy ARN that sets the maximum permissions for the IAM roles created by the environment. **[IMMUTABLE]**
- `resource_prefix` (String) Resource prefix used for provisioned resources **[IMMUTABLE]**
- `skip_deprovision_on_destroy` (Boolean) Set to `true` will delete without waiting for environment deprovisioning. Use this with precaution, it may end up with dangling resources in your cloud provider (default `false`).
- `tags` (Attributes List) Tags to apply to AWS resources. (see [below for nested schema](#nestedatt--tags))
- `timeouts` (Block, Optional) (see [below for nested schema](#nestedblock--timeouts))
- `zones` (List of String) Explicit list of AWS availability zones. At least 2 required. ⚠️ Existing zones cannot be removed or replaced once added; only new zones may be appended.

		Examples:
		- ["us-east-1a", "us-east-1b"]
		- ["sa-east-1c", "sa-east-1d"]

### Read-Only

- `id` (String) ID of the environment (automatically generated based on the name)
- `spec_revision` (Number) Spec revision

<a id="nestedatt--node_groups"></a>
### Nested Schema for `node_groups`

Required:

- `capacity_per_zone` (Number) Maximum number of instances per availability zone.
- `node_type` (String) Instance type ([docs](https://aws.amazon.com/ec2/instance-types/))

		Examples:
		- "t4g.large"
- `reservations` (Set of String) Types of workload that are allowed to be scheduled onto the nodes that belong to this group.

		Possible values:
		- "SYSTEM" (at least one node group must include a SYSTEM reservation)
		- "CLICKHOUSE"
		- "ZOOKEEPER" (hosts the environment coordination service, which can be either ZooKeeper or ClickHouse Keeper; the engine is chosen by Altinity.Cloud, not by this value)

Optional:

- `name` (String) Unique (among environment node groups) node group identifier.
- `zones` (List of String) Availability zones. Check possible available zones in your cloud provider documentation. Defaults to the environment zones.


<a id="nestedatt--assumable_roles"></a>
### Nested Schema for `assumable_roles`

Required:

- `role_arn` (String) ARN of the target IAM role.


<a id="nestedatt--backups"></a>
### Nested Schema for `backups`

Optional:

- `custom_bucket` (Attributes) Custom S3 bucket configuration for backups (see [below for nested schema](#nestedatt--backups--custom_bucket))

<a id="nestedatt--backups--custom_bucket"></a>
### Nested Schema for `backups.custom_bucket`

Required:

- `name` (String) S3 bucket name for backups
- `region` (String) AWS region where the backup bucket is located
- `role_arn` (String) Authentication configuration for backup bucket access



<a id="nestedatt--clickhouse_clusters"></a>
### Nested Schema for `clickhouse_clusters`

Required:

- `disk` (Attributes) Main data volume. (see [below for nested schema](#nestedatt--clickhouse_clusters--disk))
- `node_type` (String) Node type of the cluster nodes. Must match the `node_type` of a node group with a `CLICKHOUSE` reservation.

Optional:

- `backup` (Attributes) Scheduled backups of the cluster. Their schedule and retention are managed in the Altinity Cloud Manager. Where they are stored is set by the environment's `backups`. (see [below for nested schema](#nestedatt--clickhouse_clusters--backup))
- `connection` (Attributes) How clients connect to the cluster. On existing clusters, omitting `connection` or any of its fields preserves the current settings. (see [below for nested schema](#nestedatt--clickhouse_clusters--connection))
- `extra_disks` (Attributes Map) Extra data volumes added to the default ClickHouse storage policy, keyed by volume name: 16 chars max, starting with `disk`. A volume named `diskN`, where `N` is a positive integer, is mounted at `/var/lib/clickhouseN`; any other name is mounted at `/var/lib/clickhouse<name>`. Each replica receives one volume per entry, and ClickHouse balances new data across the main and extra volumes with the `least_used` strategy. 8 maximum. (see [below for nested schema](#nestedatt--clickhouse_clusters--extra_disks))
- `image` (String) Server image, tag included, e.g. `altinity/clickhouse-server:25.8.16.10002.altinitystable`. The platform picks a current image when omitted; removing it later keeps the image the cluster runs.
- `keeper` (String) Name of the Keeper this cluster coordinates through. Must be in `clickhouse_keepers` or already exist in the environment. Required when `replicas` is greater than 1; omit it for no Keeper, or to detach the current one.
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

Optional:

- `iops` (Number) Provisioned IOPS. Honored only by storage classes that support it, such as AWS gp3 and io2. When omitted, the storage class default applies.
- `throughput_in_mibps` (Number) Provisioned throughput in MiB/s. Honored only by storage classes that support it, such as AWS gp3. When omitted, the storage class default applies.


<a id="nestedatt--clickhouse_clusters--backup"></a>
### Nested Schema for `clickhouse_clusters.backup`

Optional:

- `enabled` (Boolean) Whether scheduled backups run. When omitted, a new cluster gets the environment's default, which enables them when the environment has usable backup storage, and an existing cluster keeps its current setting. The API refuses to enable them without usable backup storage.


<a id="nestedatt--clickhouse_clusters--connection"></a>
### Nested Schema for `clickhouse_clusters.connection`

Optional:

- `public_endpoint_enabled` (Boolean) Whether the cluster's public hostnames accept connections (default `true` for new clusters). This applies to `<cluster>.<env>.altinity.cloud`, the same name under each of the environment's `custom_domains`, and their per-replica forms. Internal and private endpoint hostnames are not affected. Turning it off removes the public hostnames. The environment's public load balancer still routes the internal hostnames, so restrict who can connect with `source_ip_ranges`. Can be turned off only when the environment has `load_balancers.internal.enabled` or `load_balancers.internal.endpoint_service_allowed_principals`.
- `source_ip_ranges` (Set of String) IPv4 addresses or CIDRs allowed to connect to the cluster, through its internal and public endpoints. Set `[]` to allow any address, the default for new clusters. Connections must also pass the environment's load balancer `source_ip_ranges`. Altinity management addresses, private (RFC 1918) addresses and the environment's VPC CIDR are always allowed, so the list restricts public clients only. Connections over the MySQL protocol are not checked against it. Restrict private clients with the environment's `load_balancers.internal.source_ip_ranges`, and clients of its VPC endpoint service with `load_balancers.internal.endpoint_service_allowed_principals`.
- `zone_awareness_enabled` (Boolean) Whether connections go to replicas in the zone where they enter the environment, falling back to other zones when no replica there is available (default `true` for new clusters). Turn it off when clients connect from a single zone, so that their connections spread over replicas in all zones.


<a id="nestedatt--clickhouse_clusters--extra_disks"></a>
### Nested Schema for `clickhouse_clusters.extra_disks`

Required:

- `size_in_gib` (Number) Size in GiB. Can only be increased, never decreased.

Optional:

- `iops` (Number) Provisioned IOPS. Honored only by storage classes that support it, such as AWS gp3 and io2. When omitted, the storage class default applies.
- `throughput_in_mibps` (Number) Provisioned throughput in MiB/s. Honored only by storage classes that support it, such as AWS gp3. When omitted, the storage class default applies.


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

Optional:

- `iops` (Number) Provisioned IOPS. Honored only by storage classes that support it, such as AWS gp3 and io2. When omitted, the storage class default applies.
- `throughput_in_mibps` (Number) Provisioned throughput in MiB/s. Honored only by storage classes that support it, such as AWS gp3. When omitted, the storage class default applies.



<a id="nestedatt--datadog"></a>
### Nested Schema for `datadog`

Optional:

- `domain` (String) Datadog site parameter (e.g. `us3.datadoghq.com`, `datadoghq.eu`). Defaults to `datadoghq.com`.
- `enabled` (Boolean) Set to `true` if the Datadog agent is enabled, `false` otherwise (default `false`).
- `enc_api_key` (String, Sensitive) Datadog encrypted API key. Write-only — set to configure or rotate the key.
- `logs_enabled` (Boolean) Set to `true` to enable ClickHouse log collection, `false` otherwise (default `false`).
- `metrics_enabled` (Boolean) Set to `true` to enable ClickHouse metrics collection, `false` otherwise (default `false`).


<a id="nestedatt--eks_access_entries"></a>
### Nested Schema for `eks_access_entries`

Required:

- `access_level` (String) Access granted to the principal: `ADMIN` (full cluster administration), `READ_WRITE` (read and write access to namespaced resources) or `READ_ONLY`.
- `principal_arn` (String) ARN of the IAM role or user to grant access to.


<a id="nestedatt--endpoints"></a>
### Nested Schema for `endpoints`

Required:

- `alias` (String) By default, VPC endpoints get assigned $endpoint_service_id.$env_name.altinity.cloud DNS record. Alias allows to override DNS record name to `$alias.$env_name.altinity.cloud`.
- `service_name` (String) VPC endpoint service name in com.amazonaws.vpce.$region.$endpoint_service_id format.

Optional:

- `private_dns` (Boolean) `true` indicates whether to associate a private hosted zone with the specified VPC (default `false`).


<a id="nestedatt--external_buckets"></a>
### Nested Schema for `external_buckets`

Required:

- `name` (String) External bucket name.

Optional:

- `kms_key_arn` (String) Optional ARN of a customer-managed KMS key used to encrypt this bucket. When set, the ClickHouse IRSA role is granted KMS decrypt/encrypt permissions on the key so SSE-KMS-encrypted objects in the bucket can be read and written (e.g. when the bucket backs a ClickHouse external disk). The key is owned by the customer; bucket-level encryption is not managed by Altinity. The env-region constraint that applies to the env-level KMS key does not apply here — the key may be in any region from the env's perspective. S3 still requires the key to be in the bucket's region (or to be a KMS multi-region key with a replica in the bucket's region); that is the customer's responsibility and is not validated here.


<a id="nestedatt--iceberg"></a>
### Nested Schema for `iceberg`

Required:

- `catalogs` (Attributes List) List of Iceberg catalogs. (see [below for nested schema](#nestedatt--iceberg--catalogs))

<a id="nestedatt--iceberg--catalogs"></a>
### Nested Schema for `iceberg.catalogs`

Required:

- `type` (String) Catalog type.

		Possible values:
		- "S3": S3 bucket-based catalog
		- "S3_TABLE": S3 Tables-based catalog

Optional:

- `anonymous_access_enabled` (Boolean) Whether anonymous access is enabled (default `false`).
- `custom_s3_bucket` (String) Custom S3 bucket name.
- `custom_s3_bucket_path` (String) Path within the custom S3 bucket.
- `custom_s3_table_bucket_arn` (String) ARN of the S3 Tables bucket.
- `maintenance` (Attributes) Maintenance configuration for the catalog. (see [below for nested schema](#nestedatt--iceberg--catalogs--maintenance))
- `name` (String) Catalog name. Empty name represents the default catalog.
- `watches` (Attributes List) Table watch configurations. (see [below for nested schema](#nestedatt--iceberg--catalogs--watches))

<a id="nestedatt--iceberg--catalogs--maintenance"></a>
### Nested Schema for `iceberg.catalogs.maintenance`

Optional:

- `enabled` (Boolean) Whether maintenance is enabled (default `true`).


<a id="nestedatt--iceberg--catalogs--watches"></a>
### Nested Schema for `iceberg.catalogs.watches`

Required:

- `table` (String) Table name to watch.

Optional:

- `paths_relative_to_table_location` (List of String) Paths relative to table location to watch.




<a id="nestedatt--load_balancers"></a>
### Nested Schema for `load_balancers`

Optional:

- `internal` (Attributes) Internal load balancer configuration. Accessible via `*.internal.$env_name.altinity.cloud`. (see [below for nested schema](#nestedatt--load_balancers--internal))
- `public` (Attributes) Public load balancer configuration. Accessible via `*.$env_name.altinity.cloud`. (see [below for nested schema](#nestedatt--load_balancers--public))

<a id="nestedatt--load_balancers--internal"></a>
### Nested Schema for `load_balancers.internal`

Optional:

- `cross_zone` (Boolean) `true` indicates that traffic should be distributed across all specified availability zones, `false` otherwise. (default `false`).
- `enabled` (Boolean) Set to `true` if load balancer is enabled, `false` otherwise. (default `false`)
- `endpoint_service_allowed_principals` (Set of String) ARNs for AWS principals that are allowed to create VPC endpoints.

		Examples:
		- "arn:aws:iam::$account_id:root"
- `endpoint_service_supported_regions` (Set of String) List of supported regions for VPC endpoints.

		Example: ["us-east-1", "sa-east-1"]
- `source_ip_ranges` (List of String) IP addresses/blocks to allow traffic from (default `"0.0.0.0/0"`).


<a id="nestedatt--load_balancers--public"></a>
### Nested Schema for `load_balancers.public`

Optional:

- `cross_zone` (Boolean) `true` indicates that traffic should be distributed across all specified availability zones, `false` otherwise. (default `false`).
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

- `vpc_id` (String) Target VPC ID.

Optional:

- `aws_account_id` (String) ID of the AWS account ([docs](https://docs.aws.amazon.com/IAM/latest/UserGuide/console_account-alias.html#ViewYourAWSId)) in which to provision AWS resources. **[IMMUTABLE]**
- `vpc_region` (String) Target VPC region (defaults to environment region).


<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `key` (String) Name of the key
- `value` (String) Value of the key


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

resource "altinitycloud_env_aws" "this" {
  # ... other configuration ...

  allow_clickhouse_data_loss = var.allow_clickhouse_data_loss
}
```

## Deprovision / Destroy

By default, environments are protected against accidental deletion. The following attributes control the destroy behavior:

- **`force_destroy`** - Must be set to `true` and applied **before** running `terraform destroy`. Acts as a safety lock to prevent accidental deletion. Without a successful `terraform apply` after setting this flag, `terraform destroy` will fail.

- **`force_destroy_clusters`** - Set to `true` to automatically delete all provisioned clusters during the environment deletion. By default, `terraform destroy` will fail if there are active clusters in the environment.

- **`skip_deprovision_on_destroy`** - Set to `true` to skip the cloud resource cleanup and delete the environment record immediately. Common use cases: when the environment was created with an immutable misconfiguration (e.g., wrong region or CIDR) and no cloud infrastructure was actually provisioned, or when you prefer to manually clean up the cloud resources created by the environment (not recommended). **Use with caution**: if cloud resources were provisioned, they will be left behind (VPCs, subnets, etc.) and must be cleaned up manually.

- **`allow_delete_while_disconnected`** - Set to `true` to allow deletion when the environment is in a `DISCONNECTED` state. This is commonly needed together with `skip_deprovision_on_destroy` when no infrastructure was created due to a configuration error (e.g., AWS account mismatch). In that scenario the environment never connects, and without this flag the destroy will always time out.

### Typical destroy workflow

1. Set `force_destroy = true` (and optionally `force_destroy_clusters = true`) in your configuration.
2. Run `terraform apply` to update the state.
3. Run `terraform destroy`.

```hcl
resource "altinitycloud_env_aws" "this" {
  # ... other configuration ...

  force_destroy          = true
  force_destroy_clusters = true
}
```
## Import

Import is supported using the following syntax:

```shell
# Import the environment only. Its ClickHouse clusters and Keepers stay unmanaged.
terraform import altinitycloud_env_aws.this "replace-with-environment-name"

# Import the environment together with the ClickHouse clusters and Keepers Terraform should manage.
terraform import altinitycloud_env_aws.this "replace-with-environment-name:clusters=analytics,events;keepers=keeper"
```

The same IDs work in an `import` block.

An environment name on its own imports no ClickHouse clusters or Keepers. Terraform then leaves them alone, and declaring one of their names is rejected. To have Terraform manage existing clusters and Keepers, for example ones created through the API or ones whose state was lost, list them in the ID: `<env>:clusters=<name>,<name>;keepers=<name>`.

- Only the listed entries are imported. The rest stay unmanaged.
- The import fails if the environment has no cluster or Keeper with a listed name.
- The API never returns user passwords, so the first apply after the import sends the passwords in your configuration again.
- To take over more entries later, run `terraform state rm` on the environment, then import it again with an ID that lists every cluster and Keeper Terraform should manage, including the ones it already did.
