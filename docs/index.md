---
layout: ""
page_title: "Provider: altinitycloud"
description: |-
  The Altinity.Cloud provider.
---

# Altinity.Cloud Provider

The Terraform provider for [Altinity.Cloud](https://altinity.cloud/).

## Authentication

To use this provider you'll need to obtain Altinity.Cloud API Token:

1. Log in to [ACM](https://acm.altinity.cloud/).
2. Go to "My Account", "Anywhere API Access" tab.
3. Click "GENERATE KEY".

> Make sure to copy your token. You won't be able to see it again.

## Configuration

```terraform
terraform {
  required_providers {
    altinitycloud = {
      source = "altinity/altinitycloud"
      # https://github.com/altinity/terraform-provider-altinitycloud/blob/master/CHANGELOG.md
      version = "0.7.4"
    }
  }
}

provider "altinitycloud" {
  # `api_token` can be omitted if ALTINITYCLOUD_API_TOKEN env var is set.
  api_token = "XXXXXXXXXXXXXXXXXXXXXXXX"
}
```

<!-- Maintained by hand: `api_url` and `ca_crt` are internal knobs and stay out of the published schema. -->
## Schema

### Optional

- `api_token` (String, Sensitive) Altinity.Cloud API Token.
The value can be omitted if `ALTINITYCLOUD_API_TOKEN` environment variable is set.

## Environment Management

There are 3 types of environments supported by [Altinity.Cloud Anywhere](https://altinity.cloud/):
- BYOC: Bring Your Own Cloud,
  where you connect your *AWS/GCP/Azure/HCloud* account/project to Altinity.Cloud & everything (networking stack, compute, etc)
  is provisioned/managed inside your cloud account/project.
- BYOK: Bring Your Own Kubernetes,
  where you connect a Kubernetes cluster. Altinity.Cloud manages the ClickHouse clusters, while you manage the rest.
- Altinity-hosted, where the environment runs in a cloud account owned by Altinity and there is no account of yours to connect.

~> **Note:** Altinity-hosted environments are disabled by default. Contact Altinity support (see [Support](#support)) to have them enabled for your account before using `altinitycloud_env_aws_hosted` or `altinitycloud_env_gcp_hosted`.

See

- [`altinitycloud_env_aws` resource examples](resources/env_aws#example-usage)
  on how to create Bring Your Own Cloud (BYOC) AWS environment.
- [`altinitycloud_env_gcp` resource examples](resources/env_gcp#example-usage)
  on how to create Bring Your Own Cloud (BYOC) GCP environment.
- [`altinitycloud_env_azure` resource examples](resources/env_azure#example-usage)
  on how to create Bring Your Own Cloud (BYOC) Azure environment.
- [`altinitycloud_env_hcloud` resource examples](resources/env_hcloud#example-usage)
  on how to create Bring Your Own Cloud (BYOC) HCloud environment.
- [`altinitycloud_env_k8s` resource examples](resources/env_k8s#example-usage)
  on how to create Bring Your Own Kubernetes (BYOK) environment.
- [`altinitycloud_env_aws_hosted` resource examples](resources/env_aws_hosted#example-usage)
  on how to create an Altinity-hosted AWS environment.
- [`altinitycloud_env_gcp_hosted` resource examples](resources/env_gcp_hosted#example-usage)
  on how to create an Altinity-hosted GCP environment.

### ClickHouse Clusters

ClickHouse clusters and Keepers are declared inside the environment resource. See the [ClickHouse clusters guide](guides/clickhouse-clusters) for a minimal setup, day-2 operations and advanced configuration. Currently supported on `altinitycloud_env_aws`, `altinitycloud_env_aws_hosted`, `altinitycloud_env_gcp` and `altinitycloud_env_gcp_hosted`.

### Asynchronous Provisioning

Environment provisioning is **asynchronous**. When Terraform creates an environment resource, the API accepts the specification and returns immediately — the actual cloud infrastructure is provisioned in the background. This means `terraform apply` may succeed while the environment is still being set up.

To detect provisioning failures, always use the corresponding `altinitycloud_env_*_status` data source after the environment resource. This data source waits until the environment is fully reconciled and surfaces any errors. Without it, Terraform cannot report provisioning problems.

## Troubleshooting

### Invalid or missing API token

```
Missing Altinity.Cloud API Token
ALTINITYCLOUD_API_TOKEN environment variable or "api_token" provider attribute required.
```

Make sure you have set the `ALTINITYCLOUD_API_TOKEN` environment variable or the `api_token` provider attribute. If the token is set but you get an `invalid API token` error, generate a new one from [ACM](https://acm.altinity.cloud/) under "My Account" > "Anywhere API Access".

### Immutable attribute modified

```
Immutable Attribute
{attribute_name} is immutable and cannot be modified after creation.
```

Some attributes like `name`, `region`, and `cidr` cannot be changed after the environment is created. To change them, you need to destroy the environment and create a new one. See the [Deprovision / Destroy](#deprovision--destroy) section in each environment resource for details.

### Environment provisioning errors

During provisioning, the environment status may report errors like:

- **`DISCONNECTED`** / **`K8S_DISCONNECTED`** — This status is **expected** during the first provisioning of a new environment while the cloud connect setup is being established. If it persists after provisioning completes, verify that the cloud connect setup was completed correctly.
- **`CLOUD_PROVIDER_ACCESS_DENIED`** — The credentials or permissions provided to Altinity.Cloud are insufficient. Check IAM roles, service accounts, or service principals depending on your cloud provider.
- **`CLOUD_PROVIDER_QUOTA_EXCEEDED`** — Your cloud provider account has reached a resource quota limit. Request a quota increase from your cloud provider.
- **`CLOUD_PROVIDER_RESOURCE_NOT_FOUND`** / **`GCP_PROJECT_NOT_FOUND`** — A referenced cloud resource (e.g., project, subscription, account) does not exist. Verify the resource identifiers in your configuration.

These errors are visible in the `altinitycloud_env_*_status` data source and in the [ACM](https://acm.altinity.cloud/) UI.

### MFA timeout during destroy

```
timeout reached while waiting for MFA to be confirmed.
Please check your MFA device, confirm deletion and run `terraform destroy` again
```

If your organization has MFA enabled, environment deletion requires manual approval. After running `terraform destroy`, confirm the deletion on your MFA device within 5 minutes. If the timeout is reached, simply run `terraform destroy` again.

### Destroying an environment

Environment deletion is protected by default and requires specific flags to be set before running `terraform destroy`. Common issues include: the environment being locked (`force_destroy`), having active clusters (`force_destroy_clusters`), or being disconnected (`allow_delete_while_disconnected`).

See the **Deprovision / Destroy** section in each environment resource for detailed instructions:
- [`altinitycloud_env_aws`](resources/env_aws#deprovision--destroy)
- [`altinitycloud_env_gcp`](resources/env_gcp#deprovision--destroy)
- [`altinitycloud_env_azure`](resources/env_azure#deprovision--destroy)
- [`altinitycloud_env_hcloud`](resources/env_hcloud#deprovision--destroy)
- [`altinitycloud_env_k8s`](resources/env_k8s#deprovision--destroy)
- [`altinitycloud_env_aws_hosted`](resources/env_aws_hosted#deprovision--destroy)
- [`altinitycloud_env_gcp_hosted`](resources/env_gcp_hosted#deprovision--destroy)

## Support

If you need help, reach out to us via Slack:

- **Enterprise customers**: Use your organization's dedicated Altinity Slack channel.
- **Community**: Join the [AltinityDB workspace](https://altinitydbworkspace.slack.com/) and post in the **#terraform** channel.
