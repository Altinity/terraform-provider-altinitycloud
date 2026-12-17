package common

// Shared descriptions.
const ID_DESCRIPTION = "ID of the environment (automatically generated based on the name)"
const NAME_DESCRIPTION = `A globally-unique environment identifier. **[IMMUTABLE]**

		- All environment names must start with your account name as prefix.
		- ⚠️ Changing environment name after creation will force a resource replacement.

		Examples:
		- "acme-staging" (where "acme" is your account name)
`
const CIDR_DESCRIPTION = `VPC CIDR block from the private IPv4 address ranges as specified in RFC 1918 (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16). At least /21 required. **[IMMUTABLE]**

		Examples:
		- "10.136.0.0/21"
		- "172.20.0.0/21"
`
const CUSTOM_DOMAIN_DESCRIPTION = "Deprecated. Use `custom_domains` instead."
const CUSTOM_DOMAINS_DESCRIPTION = `Custom domains.

		Examples:
		- "example.com"
		- "foo.bar.com"

		For each custom domain you specify, please create the following DNS records:
		` + "`" + `CNAME _acme-challenge.<custom_domain>. $env_name.altinity.cloud.` + "`" + `

		E.g. for the above examples your records should be:
		- ` + "`" + `CNAME _acme-challenge.example.com. $env_name.altinity.cloud.` + "`" + `
		- ` + "`" + `CNAME _acme-challenge.foo.bar.com. $env_name.altinity.cloud.` + "`" + `

		This will allow altinity to automatically provision a certificate for your custom domain.

		You should also setup a CNAME to point from your custom domain to the environment public loadbalancer:

		 - ` + "`" + `CNAME *.<custom_domain>. _.$env_name.altinity.cloud.` + "`" + `

		So for the above examples you would have two additional CNAME records:

		- ` + "`" + `CNAME *.example.com. _.$env_name.altinity.cloud.` + "`" + `
		- ` + "`" + `CNAME *.foo.bar.com. _.$env_name.altinity.cloud.` + "`" + `
`
const SOURCE_IP_RANGES_DESCRIPTION = " IP addresses/blocks to allow traffic from (default `\"0.0.0.0/0\"`)."
const MAINTENANCE_WINDOW_DAYS_DESCRIPTION = `Days on which maintenance can take place.

		Possible values:
		- "MONDAY"
		- "TUESDAY"
		- "WEDNESDAY"
		- "THURSDAY"
		- "FRIDAY"
		- "SATURDAY"
		- "SUNDAY"
`
const MAINTENANCE_WINDOW_NAME_DESCRIPTION = "Maintenance window identifier"
const MAINTENANCE_WINDOW_HOUR_DESCRIPTION = "Hour of the day in [0, 23] range."
const MAINTENANCE_WINDOW_LENGTH_IN_HOURS_DESCRIPTION = "Maintenance window length in hours. 4h min, 24h max."
const MAINTENANCE_WINDOW_ENABLED_DESCRIPTION = "Set to `true` if maintenance window is enabled, `false` otherwise. (default `false`)"
const MAINTENANCE_WINDOW_DESCRIPTION = "List of maintenance windows during which automatic maintenance is permitted. By default updates are applied as soon as they are available."
const KEY_DESCRIPTION = "Name of the key"
const VALUE_DESCRIPTION = "Value of the key"
const LOAD_BALANCING_STRATEGY_DESCRIPTION = `Load balancing strategy for the environment.

		Possible Values:
		- "ROUND_ROBIN": load balance traffic across all zones in round-robin fashion (default)
		- "ZONE_BEST_EFFORT": keep traffic within same zone
`
const LOAD_BALANCER_PUBLIC_DESCRIPTION = "Public load balancer configuration. Accessible via `*.$env_name.altinity.cloud`."
const LOAD_BALANCER_INTERNAL_DESCRIPTION = "Internal load balancer configuration. Accessible via `*.internal.$env_name.altinity.cloud`."
const LOAD_BALANCER_DESCRIPTION = "Load balancers configuration."
const LOAD_BALANCER_ENABLED_DESCRIPTION = "Set to `true` if load balancer is enabled, `false` otherwise. (default `false`)"
const NODE_GROUP_DESCRIPTION = "List of node groups. At least one required."
const NODE_GROUP_CAPACITY_PER_ZONE_DESCRIPTION = "Maximum number of instances per availability zone."
const NODE_GROUP_ZONES_DESCRIPTION = "Availability zones. Check possible available zones in your cloud provider documentation"
const NODE_GROUP_ZONES_DEFAULT_DESCRIPTION = NODE_GROUP_ZONES_DESCRIPTION + ". Defaults to the environment zones."
const NODE_GROUP_RESERVATIONS_DESCRIPTION = `Types of workload that are allowed to be scheduled onto the nodes that belong to this group.

		Possible values:
		- "SYSTEM" (at least one node group must include a SYSTEM reservation)
		- "CLICKHOUSE"
		- "ZOOKEEPER" (hosts the environment coordination service, which can be either ZooKeeper or ClickHouse Keeper; the engine is chosen by Altinity.Cloud, not by this value)
`
const NODE_GROUP_SELECTOR_DESCRIPTION = "`nodeSelector` to apply to the pods targeting this group"
const NODE_GROUP_NAME_DESCRIPTION = "Unique (among environment node groups) node group identifier."
const NODE_GROUP_TOLERATIONS = "List of tolerations to apply to the pods targeting this group"
const NODE_GROUP_TOLERATIONS_KEY = "Taint key, e.g. 'dedicated'"
const NODE_GROUP_TOLERATIONS_VALUE = "Taint value, e.g. 'clickhouse'"
const NODE_GROUP_TOLERATIONS_EFFECT = `Node taint effect.

		Possible values:
		- "NO_SCHEDULE"
		- "PREFER_NO_SCHEDULE"
		- "NO_EXECUTE"
`
const NODE_GROUP_TOLERATIONS_OPERATOR = `Node toleration operator used to match taints.

		Possible values:
		- "EQUALS"
		- "EXISTS"
`

const FORCE_DESTROY_DESCRIPTION = "Locks the environment for accidental deletion when running `terraform destroy` command. Your environment will be deleted, only when setting this parameter to `true`. Once this parameter is set to `true`, there must be a successful `terraform apply` run (before running the `terraform destroy`) to update this value in the state. Without a successful `terraform apply` after this parameter is set, this flag will have no effect. (default `false`)"
const FORCE_DESTROY_CLUSTERS_DESCRIPTION = "By default, the destroy operation will not delete any provisioned clusters and the deletion will fail until the clusters get removed. Set to `true` to remove all provisioned clusters as part of the environment deletion process."
const ALLOW_CLICKHOUSE_DATA_LOSS_DESCRIPTION = "Set to `true` to allow an update that deletes ClickHouse data: removing an entry from `clickhouse_clusters` or `clickhouse_keepers`, lowering a cluster's `shards`, or removing a key from its `extra_disks` (renaming a key removes the old disk). Without it, such a plan fails. While `true`, the plan still warns about each of these changes. It does not affect `terraform destroy`, see `force_destroy_clusters` (default `false`)."
const SKIP_PROVISIONING_ON_DESTROY_DESCRIPTION = "Set to `true` will delete without waiting for environment deprovisioning. Use this with precaution, it may end up with dangling resources in your cloud provider (default `false`)."
const ALLOW_DELETE_WHILE_DISCONNECTED_DESCRIPTION = "Set to `true` to allow deletion of the environment while it is disconnected from the cloud connect. If the the environment is not connected during the deletion process you will end up in a delete timeout (default `false`)."
const STATUS_SPEC_REVISION_DESCRIPTION = "Spec revision"
const STATUS_DATA_SOURCE_WAIT_DESCRIPTION = "When `wait_for_applied_spec_revision` is set, it polls the status until `applied_spec_revision` reaches that revision. Use this data source to wait until the environment is fully provisioned."
const STATUS_APPLIED_SPEC_REVISION_DESCRIPTION = "Applied spec revision"
const STATUS_WAIT_FOR_APPLIED_SPEC_REVISION_DESCRIPTION = "Use this attribute to wait for the environment to be fully provisioned. It will long pull environment status until it matches the applied spec revision."
const STATUS_PENDING_DELETE_DESCRIPTION = "`true` indicates that environment is pending deletion"
const STATUS_LOAD_BALANCERS_DESCRIPTION = "Load balancer status information."
const STATUS_LOAD_BALANCERS_ENDPOINT_SERVICE_NAME_DESCRIPTION = "VPC endpoint service name in com.amazonaws.vpce.$region.$endpoint_service_id format (if any)"

// AWS descriptions.
const AWS_ACCOUNT_ID_DESCRIPTION = "ID of the AWS account ([docs](https://docs.aws.amazon.com/IAM/latest/UserGuide/console_account-alias.html#ViewYourAWSId)) in which to provision AWS resources. **[IMMUTABLE]**"
const AWS_TAGS_DESCRIPTION = "Tags to apply to AWS resources."

const AWS_REGION_DESCRIPTION = `AWS region ([docs](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.RegionsAndAvailabilityZones.html#Concepts.RegionsAndAvailabilityZones.Regions)). **[IMMUTABLE]**

		Examples:
		- "us-east-1"
		- "sa-east-1"
`
const AWS_ZONES_DESCRIPTION = `Explicit list of AWS availability zones. At least 2 required. ⚠️ Existing zones cannot be removed or replaced once added; only new zones may be appended.

		Examples:
		- ["us-east-1a", "us-east-1b"]
		- ["sa-east-1c", "sa-east-1d"]
`
const AWS_LOAD_BALANCER_CROSS_ZONE_DESCRIPTION = "`true` indicates that traffic should be distributed across all specified availability zones, `false` otherwise. (default `false`)."
const AWS_LOAD_BALANCER_ENDPOINT_SERVICE_ALLOWED_PRINCIPALS_DESCRIPTION = `ARNs for AWS principals that are allowed to create VPC endpoints.

		Examples:
		- "arn:aws:iam::$account_id:root"
`
const AWS_LOAD_BALANCER_ENDPOINT_SERVICE_SUPPORTED_REGIONS_DESCRIPTION = `List of supported regions for VPC endpoints.

		Example: ["us-east-1", "sa-east-1"]
`
const AWS_NODE_GROUP_NODE_TYPE_DESCRIPTION = `Instance type ([docs](https://aws.amazon.com/ec2/instance-types/))

		Examples:
		- "t4g.large"
`
const EXTERNAL_BUCKET_DESCRIPTION = `List of external S3 buckets to allow access to.

		- Without a permissions boundary: listing the buckets here is enough, the environment's IAM roles are granted access to them.
		- With a permissions boundary (` + "`enable_permissions_boundary = true`" + ` in the ` + "`altinitycloud_connect_aws`" + ` module): the same bucket names **must also** be passed to that module's ` + "`external_buckets`" + ` variable, otherwise the boundary caps the IAM roles and access is blocked (` + "`AccessDenied`" + ` on ` + "`s3:ListBucket`" + `) even when the bucket policy already grants it.

		See the "AWS environment with external S3 buckets" example.
`
const ASSUMABLE_ROLES_DESCRIPTION = "IAM roles that ClickHouse workloads can assume."
const ASSUMABLE_ROLE_ARN_DESCRIPTION = "ARN of the target IAM role."
const EXTERNAL_BUCKET_NAME_DESCRIPTION = "External bucket name."
const EXTERNAL_BUCKET_KMS_KEY_ARN_DESCRIPTION = "Optional ARN of a customer-managed KMS key used to encrypt this bucket. When set, the ClickHouse IRSA role is granted KMS decrypt/encrypt permissions on the key so SSE-KMS-encrypted objects in the bucket can be read and written (e.g. when the bucket backs a ClickHouse external disk). The key is owned by the customer; bucket-level encryption is not managed by Altinity. The env-region constraint that applies to the env-level KMS key does not apply here — the key may be in any region from the env's perspective. S3 still requires the key to be in the bucket's region (or to be a KMS multi-region key with a replica in the bucket's region); that is the customer's responsibility and is not validated here."
const PEERING_CONNECTION_DESCRIPTION = "AWS environment VPC peering configuration."
const PEERING_CONNECTION_ID_DESCRIPTION = "VPC peering connection ID."
const PEERING_CONNECTION_VPC_ID_DESCRIPTION = "Target VPC ID."
const PEERING_CONNECTION_VPC_REGION_DESCRIPTION = "Target VPC region (defaults to environment region)."
const ENDPOINT_DESCRIPTION = "AWS environment VPC endpoint configuration"
const ENDPOINT_SERVICE_NAME_DESCRIPTION = "VPC endpoint service name in com.amazonaws.vpce.$region.$endpoint_service_id format."
const ENDPOINT_ALIAS_DESCRIPTION = "By default, VPC endpoints get assigned $endpoint_service_id.$env_name.altinity.cloud DNS record. Alias allows to override DNS record name to `$alias.$env_name.altinity.cloud`."
const ENDPOINT_PRIVATE_DNS_DESCRIPTION = "`true` indicates whether to associate a private hosted zone with the specified VPC (default `false`)."
const CLOUD_CONNECT_DESCRIPTION = "`true` indicates that cloud resources are to be managed via altinity/cloud-connect and `false` means direct management (default `true`). **[IMMUTABLE]**"
const MFA_DESCRIPTION = "`true` requires MFA confirmation for destructive operations on the environment (default `true`). Can be enabled on an existing environment, but cannot be disabled once enabled."
const PERMISSIONS_BOUNDARY_POLICY_ARN_DESCRIPTION = "Policy ARN that sets the maximum permissions for the IAM roles created by the environment. **[IMMUTABLE]**"
const KMS_KEY_ARN_DESCRIPTION = "ARN of the customer's KMS key for encrypting Altinity-provisioned data buckets and EBS volumes. **[IMMUTABLE]**"
const RESOURCE_PREFIX_DESCRIPTION = "Resource prefix used for provisioned resources **[IMMUTABLE]**"
const NAT_DESCRIPTION = "Enable AWS NAT Gateway. **[IMMUTABLE]**"
const AWS_BACKUPS_DESCRIPTION = "Configuration for backup storage"
const AWS_ENV_BACKUPS_DESCRIPTION = AWS_BACKUPS_DESCRIPTION + ". Whether each ClickHouse cluster runs backups is set separately, by its `backup.enabled` in `clickhouse_clusters`."
const AWS_BACKUPS_CUSTOM_BUCKET_DESCRIPTION = "Custom S3 bucket configuration for backups"
const AWS_BACKUPS_BUCKET_DESCRIPTION = "S3 bucket name for backups"
const AWS_BACKUPS_REGION_DESCRIPTION = "AWS region where the backup bucket is located"
const AWS_BACKUPS_AUTH_DESCRIPTION = "Authentication configuration for backup bucket access"
const AWS_RESOURCES_DESCRIPTION = "AWS resources associated with the environment."
const AWS_RESOURCES_ID_DESCRIPTION = "AWS resource ID."
const AWS_RESOURCES_ARN_DESCRIPTION = "AWS resource ARN."
const AWS_RESOURCES_NAME_DESCRIPTION = "AWS resource name."

// GCP descriptions.
const GCP_REGION_DESCRIPTION = `GCP region ([docs](https://cloud.google.com/about/locations)). **[IMMUTABLE]**

		Examples:
		- "us-west1".
`
const GCP_ZONES_DESCRIPTION = `Explicit list of GCP zones. At least 2 required. ⚠️ Existing zones cannot be removed or replaced once added; only new zones may be appended.

		Examples:
		- ["us-west1-a", "us-west1-b"]
`
const GCP_NODE_GROUP_NODE_TYPE_DESCRIPTION = `Machine type ([docs](https://cloud.google.com/compute/docs/machine-resource)).

		Examples:
		- "e2-standard-2"
`
const AZURE_NODE_GROUP_NODE_TYPE_DESCRIPTION = `VM size ([docs](https://learn.microsoft.com/en-us/azure/virtual-machines/sizes/overview)).

		Examples:
		- "Standard_B2s_v2"
`
const HCLOUD_NODE_GROUP_NODE_TYPE_DESCRIPTION = `Server type ([docs](https://docs.hetzner.com/cloud/servers/overview)).

		Examples:
		- "cpx11"
		- "ccx23"
`
const GCP_PROJECT_ID_DESCRIPTION = "ID of the GCP project ([docs](https://support.google.com/googleapi/answer/7014113?hl=en#:~:text=The%20project%20ID%20is%20a,ID%20or%20create%20your%20own.)) in which to provision GCP resources. **[IMMUTABLE]**"
const GCP_PEERING_CONNECTION_DESCRIPTION = "Network peering configuration."
const GCP_PEERING_CONNECTION_PROJECT_ID_DESCRIPTION = "Target network's project ID."
const GCP_PEERING_CONNECTION_NETWORK_NAME_DESCRIPTION = "Target network name."
const GCP_PRIVATE_SERVICE_CONNECTIONS_DESCRIPTION = "Private service connections. Each `name` must be unique."
const GCP_PRIVATE_SERVICE_CONNECTION_NAME_DESCRIPTION = "Name of the private service connection."
const GCP_PRIVATE_SERVICE_CONNECTION_TARGET_DESCRIPTION = "GCP service attachment resource name (e.g. `projects/my-service-project/regions/us-central1/serviceAttachments/my-service`)."
const GCP_PRIVATE_SERVICE_CONNECTION_ALIAS_DESCRIPTION = "Alias of the private service connection."
const GCP_PRIVATE_SERVICE_CONSUMERS_DESCRIPTION = "Project IDs allowed to connect through Private Service Connect, in `projectID=connectionLimit` format. `connectionLimit` is the maximum number of Private Service Connect endpoints the project can create against the environment and defaults to 1 when omitted (e.g. `[\"project1\", \"project2=5\"]`)."
const GCP_LABELS_DESCRIPTION = "Labels to apply to GCP resources."

// K8S descriptions.
const K8S_NODE_GROUP_NODE_TYPE_DESCRIPTION = "node.kubernetes.io/instance-type value."
const K8S_NODE_GROUP_ZONES_DESCRIPTION = "topology.kubernetes.io/zone values. ⚠️ Existing zones cannot be removed or replaced once added; only new zones may be appended."
const K8S_LOAD_BALANCER_ANNOTATIONS_DESCRIPTION = "List of annotations for the load balancer"
const DISTRIBUTION_DESCRIPTION = `Kubernetes distribution. **[IMMUTABLE]**

		Possible values:
		- "AKS"
		- "EKS"
		- "GKE"
		- "CUSTOM"
`
const CUSTOM_NODE_TYPES_DESCRIPTION = "Custom node types"
const CUSTOM_NODE_TYPES_NAME_DESCRIPTION = "Custom node type unique identifier"
const CUSTOM_NODE_TYPES_CPU_ALLOCATABLE_DESCRIPTION = "Number of allocatable virtual cores"
const CUSTOM_NODE_TYPES_MEMORY_ALLOCATABLE__DESCRIPTION = "Amount of allocatable memory in bytes"
const STORAGE_CLASSES_DESCRIPTION = "Kubernetes storage classes available to clusters and keepers. At least one required. Classes must already exist in the Kubernetes cluster (not validated by the API). A class used by a cluster or keeper of this environment cannot be removed from the list."
const STORAGE_CLASSES_DATA_SOURCE_DESCRIPTION = "Kubernetes storage classes available to clusters and keepers."
const STORAGE_CLASSES_NAME_DESCRIPTION = "Storage class name"
const LOGS_DESCRIPTION = "Kubernetes environment logs configuration"
const STORAGE_DESCRIPTION = "Storage backend configuration"
const S3_STORAGE_DESCRIPTION = "Amazon S3 configuration"
const GCS_STORAGE_DESCRIPTION = "Google Cloud Storage configuration"
const BUCKET_NAME_DESCRIPTION = "Bucket name"
const METRICS_DESCRIPTION = "Metrics configuration"
const METRICS_RETENTION_PERIOD_IN_DAYS_DESCRIPTION = "Metrics retention period in days (default `30`)."

// Azure descriptions.
const AZURE_CUSTOM_DOMAIN_DESCRIPTION = "Deprecated. Use `custom_domains` instead."
const AZURE_CUSTOM_DOMAINS_DESCRIPTION = `Custom domains.

		Examples:
		- "example.com"
		- "foo.bar.com"

		For each custom domain you specify, please create the following DNS records:
		` + "`" + `CNAME _acme-challenge.<custom_domain>. $env_name.altinity.cloud.` + "`" + `

		E.g. for the above examples your records should be:
		- ` + "`" + `CNAME _acme-challenge.example.com. $env_name.altinity.cloud.` + "`" + `
		- ` + "`" + `CNAME _acme-challenge.foo.bar.com. $env_name.altinity.cloud.` + "`" + `
`
const AZURE_ZONES_DESCRIPTION = `Explicit list of Azure availability zones. At least 2 required. ⚠️ Existing zones cannot be removed or replaced once added; only new zones may be appended.

		Examples:
		- ["eastus-1", "eastus-2"]
`
const AZURE_REGION_DESCRIPTION = `Azure region ([docs](https://azure.microsoft.com/en-us/explore/global-infrastructure/geographies/#overview)). **[IMMUTABLE]**

		Examples:
		- "eastus"
		- "westus"
`

const AZURE_TENANT_ID_DESCRIPTION = "ID of the Azure Active Directory tenant for user identity and access management. **[IMMUTABLE]**"
const AZURE_SUBSCRIPTION_ID_DESCRIPTION = "ID linking the environment to a specific Azure subscription for resource management. **[IMMUTABLE]**"
const AZURE_PRIVATE_LINK_SERVICE_DESCRIPTION = "Azure Private Link service configuration."
const AZURE_PRIVATE_LINK_SERVICE_ALIAS_DESCRIPTION = "Private Link Service Alias / DNS Name in prefix.GUID.suffix format."
const AZURE_PRIVATE_LINK_SERVICE_ALLOWED_SUBSCRIPTIONS_DESCRIPTION = "Lists subscription IDs permitted for Private Link access, securing service connections."
const AZURE_TAGS_DESCRIPTION = "Tags to apply to Azure resources."

// HCloud descriptions.
const HCLOUD_TOKEN_ENC_DESCRIPTION = "HCloud token (stored encrypted)"
const HCLOUD_NETWORK_ZONE_DESCRIPTION = `HCloud network ([docs](https://docs.hetzner.com/cloud/general/locations)). **[IMMUTABLE]**

		Examples:
		- "us-west".
`
const HCLOUD_LOCATIONS_DESCRIPTION = `Explicit list of HCloud locations. Currently supports single location only. ⚠️ Existing locations cannot be removed or replaced once added; only new locations may be appended.

		Examples:
		- ["hil"]
`
const HCLOUD_WIREGUARD_PEERS_DESCRIPTION = "HCloud Wireguard peer configuration."
const HCLOUD_WIREGUARD_PEERS_PUBLIC_KEY_DESCRIPTION = "Peer public key."
const HCLOUD_WIREGUARD_PEERS_ALLOWED_IPS_DESCRIPTION = "A list of addresses (in CIDR notation) that should get routed to the peer."
const HCLOUD_WIREGUARD_PEERS_ENDPOINT_DESCRIPTION = "Peer endpoint."

// Iceberg descriptions.
const ICEBERG_DESCRIPTION = "Iceberg configuration for Apache Iceberg table format support."
const ICEBERG_CATALOGS_DESCRIPTION = "List of Iceberg catalogs."
const ICEBERG_CATALOG_NAME_DESCRIPTION = "Catalog name. Empty name represents the default catalog."
const ICEBERG_CATALOG_TYPE_DESCRIPTION = `Catalog type.

		Possible values:
		- "S3": S3 bucket-based catalog
		- "S3_TABLE": S3 Tables-based catalog
`
const ICEBERG_CATALOG_CUSTOM_S3_BUCKET_DESCRIPTION = "Custom S3 bucket name."
const ICEBERG_CATALOG_CUSTOM_S3_BUCKET_PATH_DESCRIPTION = "Path within the custom S3 bucket."
const ICEBERG_CATALOG_CUSTOM_S3_TABLE_BUCKET_ARN_DESCRIPTION = "ARN of the S3 Tables bucket."
const ICEBERG_CATALOG_AWS_REGION_DESCRIPTION = "AWS region for the catalog."
const ICEBERG_CATALOG_ANONYMOUS_ACCESS_ENABLED_DESCRIPTION = "Whether anonymous access is enabled (default `false`)."
const ICEBERG_CATALOG_MAINTENANCE_DESCRIPTION = "Maintenance configuration for the catalog."
const ICEBERG_CATALOG_MAINTENANCE_ENABLED_DESCRIPTION = "Whether maintenance is enabled (default `true`)."
const ICEBERG_CATALOG_WATCHES_DESCRIPTION = "Table watch configurations."
const ICEBERG_CATALOG_WATCH_TABLE_DESCRIPTION = "Table name to watch."
const ICEBERG_CATALOG_WATCH_PATHS_DESCRIPTION = "Paths relative to table location to watch."

// Metrics Endpoint descriptions.
const METRICS_ENDPOINT_DESCRIPTION = "Metrics endpoint configuration."
const METRICS_ENDPOINT_ENABLED_DESCRIPTION = "Set to `true` if metrics endpoint is enabled, `false` otherwise (default `false`)."
const METRICS_ENDPOINT_SOURCE_IP_RANGES_DESCRIPTION = "IP addresses/blocks to allow traffic from when metrics endpoint is enabled."

// Datadog descriptions.
const DATADOG_DESCRIPTION = "Datadog agent configuration."
const DATADOG_ENABLED_DESCRIPTION = "Set to `true` if the Datadog agent is enabled, `false` otherwise (default `false`)."
const DATADOG_ENC_API_KEY_DESCRIPTION = "Datadog encrypted API key. Write-only — set to configure or rotate the key."
const DATADOG_DOMAIN_DESCRIPTION = "Datadog site parameter (e.g. `us3.datadoghq.com`, `datadoghq.eu`). Defaults to `datadoghq.com`."
const DATADOG_LOGS_ENABLED_DESCRIPTION = "Set to `true` to enable ClickHouse log collection, `false` otherwise (default `false`)."
const DATADOG_METRICS_ENABLED_DESCRIPTION = "Set to `true` to enable ClickHouse metrics collection, `false` otherwise (default `false`)."

// EKS Logging descriptions.
const EKS_LOGGING_DESCRIPTION = "Enable/Disable EKS control plane logging to CloudWatch (default `false`)."

// EKS access entry descriptions.
const EKS_ACCESS_ENTRIES_DESCRIPTION = `IAM principals granted access to the environment's EKS API (Kubernetes API server). Up to 8 entries.

		The list is authoritative: updating it replaces the entries currently configured, and removing the attribute revokes every entry the provider manages.

		AWS rejects service-linked roles (` + "`arn:aws:iam::123456789012:role/aws-service-role/...`" + `) as EKS access entry principals.
`
const EKS_ACCESS_ENTRY_PRINCIPAL_ARN_DESCRIPTION = "ARN of the IAM role or user to grant access to."
const EKS_ACCESS_ENTRY_ACCESS_LEVEL_DESCRIPTION = "Access granted to the principal: `ADMIN` (full cluster administration), `READ_WRITE` (read and write access to namespaced resources) or `READ_ONLY`."

// Status verbose descriptions.
const VERBOSE_DESCRIPTION = "When enabled, prints real-time provisioning progress to the terminal (default `true`). Disable in CI/CD or non-interactive environments."

// Altinity-hosted environment descriptions.
const HOSTED_DISABLED_BY_DEFAULT_DESCRIPTION = "~> **Note:** Altinity-hosted environments are disabled by default. Contact Altinity support to have them enabled for your account."
const HOSTED_AWS_ZONE_IDS_DESCRIPTION = `Explicit list of AWS availability zone ids. At least 2 required. ⚠️ Existing zones cannot be removed or replaced once added; only new zones may be appended.

		Examples:
		- ["usw2-az1", "usw2-az2"]
		- ["use1-az1", "use1-az2"]
`
const HOSTED_AWS_CIDR_DESCRIPTION = "VPC CIDR block assigned to the environment."
const HOSTED_NODE_GROUP_ZONE_IDS_DESCRIPTION = "Availability zone ids the node group spans. Defaults to the environment zone ids."
const HOSTED_RESOURCE_PREFIX_DESCRIPTION = "Prefix applied to the names of the cloud resources created for this environment. **[IMMUTABLE]**"
const HOSTED_EXTERNAL_BUCKET_DESCRIPTION = "List of external S3 buckets to allow access to. The environment IAM roles are granted access to every bucket listed here."
const HOSTED_GCP_ZONES_DESCRIPTION = `Explicit list of GCP zones. At least 2 required. ⚠️ Existing zones cannot be removed or replaced once added; only new zones may be appended.

		Examples:
		- ["us-west1-a", "us-west1-b"]
`
const HOSTED_GCP_CIDR_DESCRIPTION = "Network CIDR block assigned to the environment."
const HOSTED_GCP_CUSTOM_DOMAINS_DESCRIPTION = CUSTOM_DOMAINS_DESCRIPTION + `
		The domain itself can point to the public load balancer too:

		- ` + "`" + `CNAME <custom_domain>. _.$env_name.altinity.cloud.` + "`" + `

		When Private Service Connect is used (` + "`" + `private_service_consumers` + "`" + `), also create these records for each custom domain:

		- ` + "`" + `CNAME _acme-challenge.psc.<custom_domain>. psc.$env_name.altinity.cloud.` + "`" + `
		- ` + "`" + `CNAME psc.<custom_domain>. _.psc.$env_name.altinity.cloud.` + "`" + `
		- ` + "`" + `CNAME *.psc.<custom_domain>. _.psc.$env_name.altinity.cloud.` + "`" + `
`
const HOSTED_GCP_PRIVATE_SERVICE_CONNECTION_NAME_DESCRIPTION = "Name of the private service connection. Each connection gets a `$name.$env_name.altinity.cloud` DNS record."
const STATUS_PRIVATE_SERVICE_ATTACHMENT_URI_DESCRIPTION = "Private Service Connect service attachment URI. Null until `private_service_consumers` is set."

const CLICKHOUSE_CLUSTERS_DESCRIPTION = "ClickHouse clusters managed by this resource, keyed by cluster name: 2-15 chars, lowercase alphanumerics and hyphens, starting and ending with an alphanumeric. Changing a key is not a rename: the old cluster is deleted along with its data and a new, empty one is created. Clusters created elsewhere are left alone, and declaring a name that already exists is rejected rather than overwritten; `terraform import` takes only the clusters and Keepers its ID lists (see Import)."
const CLICKHOUSE_CLUSTERS_DATA_SOURCE_DESCRIPTION = "Every ClickHouse cluster the API exposes in the environment, keyed by cluster name, including ones created outside Terraform. Clusters launched from ACM and swarm clusters are not listed."
const CLICKHOUSE_CLUSTER_IMAGE_DESCRIPTION = "Server image, tag included, e.g. `altinity/clickhouse-server:25.8.16.10002.altinitystable`. The platform picks a current image when omitted; removing it later keeps the image the cluster runs."
const HOSTED_CLICKHOUSE_CLUSTER_IMAGE_DESCRIPTION = CLICKHOUSE_CLUSTER_IMAGE_DESCRIPTION + " Altinity-hosted environments only accept `altinity/clickhouse-server` and `clickhouse/clickhouse-server` images."
const CLICKHOUSE_CLUSTER_NODE_TYPE_DESCRIPTION = "Node type of the cluster nodes. Must match the `node_type` of a node group with a `CLICKHOUSE` reservation."
const CLICKHOUSE_CLUSTER_ZONES_DESCRIPTION = "Zones the cluster is spread across. The first three environment zones by default. **[IMMUTABLE]**"
const CLICKHOUSE_CLUSTER_SHARDS_DESCRIPTION = "Number of shards."
const CLICKHOUSE_CLUSTER_REPLICAS_DESCRIPTION = "Number of replicas per shard."
const CLICKHOUSE_CLUSTER_STOPPED_DESCRIPTION = "Whether the cluster is kept stopped."
const CLICKHOUSE_CLUSTER_BACKUP_DESCRIPTION = "Scheduled backups of the cluster. Their schedule and retention are managed in the Altinity Cloud Manager."
const AWS_CLICKHOUSE_CLUSTER_BACKUP_DESCRIPTION = CLICKHOUSE_CLUSTER_BACKUP_DESCRIPTION + " Where they are stored is set by the environment's `backups`."
const CLICKHOUSE_CLUSTER_BACKUP_ENABLED_DESCRIPTION = "Whether scheduled backups run. When omitted, a new cluster gets the environment's default, which enables them when the environment has usable backup storage, and an existing cluster keeps its current setting. The API refuses to enable them without usable backup storage."
const CLICKHOUSE_CLUSTER_CONNECTION_DESCRIPTION = "How clients connect to the cluster. On existing clusters, omitting `connection` or any of its fields preserves the current settings."
const clickHouseClusterSourceIPRangesDescription = "IPv4 addresses or CIDRs allowed to connect to the cluster, through its internal and public endpoints. Set `[]` to allow any address, the default for new clusters. Connections must also pass the environment's load balancer `source_ip_ranges`. Altinity management addresses, private (RFC 1918) addresses and the environment's VPC CIDR are always allowed, so the list restricts public clients only. Connections over the MySQL protocol are not checked against it."
const AWS_CLICKHOUSE_CLUSTER_SOURCE_IP_RANGES_DESCRIPTION = clickHouseClusterSourceIPRangesDescription + " Restrict private clients with the environment's `load_balancers.internal.source_ip_ranges`, and clients of its VPC endpoint service with `load_balancers.internal.endpoint_service_allowed_principals`."
const HOSTED_GCP_CLICKHOUSE_CLUSTER_SOURCE_IP_RANGES_DESCRIPTION = clickHouseClusterSourceIPRangesDescription + " Restrict clients connecting through Private Service Connect with the environment's `private_service_consumers`."
const clickHouseClusterPublicEndpointDescription = "Whether the cluster's public hostnames accept connections (default `true` for new clusters). This applies to `<cluster>.<env>.altinity.cloud`, the same name under each of the environment's `custom_domains`, and their per-replica forms. Internal and private endpoint hostnames are not affected. Turning it off removes the public hostnames. The environment's public load balancer still routes the internal hostnames, so restrict who can connect with `source_ip_ranges`."
const AWS_CLICKHOUSE_CLUSTER_PUBLIC_ENDPOINT_DESCRIPTION = clickHouseClusterPublicEndpointDescription + " Can be turned off only when the environment has `load_balancers.internal.enabled` or `load_balancers.internal.endpoint_service_allowed_principals`."
const HOSTED_GCP_CLICKHOUSE_CLUSTER_PUBLIC_ENDPOINT_DESCRIPTION = clickHouseClusterPublicEndpointDescription + " Can be turned off only when the environment has `private_service_consumers`."
const CLICKHOUSE_CLUSTER_ZONE_AWARENESS_DESCRIPTION = "Whether connections go to replicas in the zone where they enter the environment, falling back to other zones when no replica there is available (default `true` for new clusters). Turn it off when clients connect from a single zone, so that their connections spread over replicas in all zones."
const CLICKHOUSE_CLUSTER_KEEPER_DESCRIPTION = "Name of the Keeper this cluster coordinates through. Must be in `clickhouse_keepers` or already exist in the environment. Required when `replicas` is greater than 1; omit it for no Keeper, or to detach the current one."
const CLICKHOUSE_CLUSTER_SERVER_SETTINGS_DESCRIPTION = "Server-level settings applied to every node, as a map of setting name to value. See https://clickhouse.com/docs/reference/settings/server-settings/settings."

const CLICKHOUSE_KEEPERS_DESCRIPTION = "ClickHouse Keepers managed by this resource, keyed by Keeper name: 2-15 chars, lowercase alphanumerics and hyphens, starting and ending with an alphanumeric. Changing a key is not a rename: the old Keeper is deleted along with its data and a new, empty one is created. Keepers created elsewhere are left alone, and declaring a name that already exists is rejected rather than overwritten; `terraform import` takes only the clusters and Keepers its ID lists (see Import)."
const CLICKHOUSE_KEEPERS_DATA_SOURCE_DESCRIPTION = "Every ClickHouse Keeper the API exposes in the environment, keyed by Keeper name, including ones created outside Terraform. Keepers used by clusters launched from ACM are not listed."
const CLICKHOUSE_KEEPER_NODE_TYPE_DESCRIPTION = "Node type of the Keeper nodes. Must match the `node_type` of a node group with a `ZOOKEEPER` reservation."
const CLICKHOUSE_KEEPER_ZONES_DESCRIPTION = "Zones the Keeper is spread across. The first three environment zones by default. **[IMMUTABLE]**"
const HOSTED_AWS_CLICKHOUSE_CLUSTER_ZONE_IDS_DESCRIPTION = "AWS availability zone IDs the cluster is spread across, e.g. `use1-az1`. The first three environment `zone_ids` by default. **[IMMUTABLE]**"
const HOSTED_AWS_CLICKHOUSE_KEEPER_ZONE_IDS_DESCRIPTION = "AWS availability zone IDs the Keeper is spread across, e.g. `use1-az1`. The first three environment `zone_ids` by default. **[IMMUTABLE]**"
const CLICKHOUSE_KEEPER_REPLICAS_DESCRIPTION = "Number of Keeper nodes. Either 1 (single node) or 3 (highly-available ensemble). An ensemble cannot be shrunk back to a single node."
const CLICKHOUSE_KEEPER_STOPPED_DESCRIPTION = "Whether the Keeper is kept stopped."

const CLICKHOUSE_DISK_DESCRIPTION = "Main data volume."
const CLICKHOUSE_DISK_SIZE_DESCRIPTION = "Size in GiB. Can only be increased, never decreased."
const CLICKHOUSE_DISK_IOPS_DESCRIPTION = "Provisioned IOPS. Honored only by storage classes that support it, such as AWS gp3 and io2. When omitted, the storage class default applies."
const CLICKHOUSE_DISK_THROUGHPUT_DESCRIPTION = "Provisioned throughput in MiB/s. Honored only by storage classes that support it, such as AWS gp3. When omitted, the storage class default applies."
const CLICKHOUSE_EXTRA_DISKS_DESCRIPTION = "Extra data volumes added to the default ClickHouse storage policy, keyed by volume name: 16 chars max, starting with `disk`. A volume named `diskN`, where `N` is a positive integer, is mounted at `/var/lib/clickhouseN`; any other name is mounted at `/var/lib/clickhouse<name>`. Each replica receives one volume per entry, and ClickHouse balances new data across the main and extra volumes with the `least_used` strategy. 8 maximum."

const CLICKHOUSE_PROFILES_DESCRIPTION = "Settings profiles users can be assigned to, keyed by profile name. A user's `profile` references the key."
const CLICKHOUSE_PROFILE_SETTINGS_DESCRIPTION = "Session-level settings this profile applies, as a map of setting name to value. See https://clickhouse.com/docs/reference/settings/session-settings."

const CLICKHOUSE_USERS_DESCRIPTION = "ClickHouse users, keyed by user name. `grafana`, `datadog`, `default`, `clickhouse_operator`, `swarm_access` and `altinity_cloud_backup` are reserved for platform users and are rejected."
const CLICKHOUSE_USERS_DATA_SOURCE_DESCRIPTION = "ClickHouse users, keyed by user name. Users the platform manages, such as `default` and `grafana`, are not listed."
const CLICKHOUSE_USER_PROFILE_DESCRIPTION = "Settings profile assigned to this user. Must be one of the cluster's `profiles` or a profile ClickHouse ships with."
const CLICKHOUSE_USER_QUOTA_DESCRIPTION = "Quota assigned to this user. Must be one of the cluster's `quotas`."
const CLICKHOUSE_USER_ACCESS_MANAGEMENT_DESCRIPTION = "Whether the user can manage access control: roles, users, grants."
const CLICKHOUSE_USER_NAMED_COLLECTION_CONTROL_DESCRIPTION = "Whether the user can create and drop named collections."
const CLICKHOUSE_USER_SHOW_NAMED_COLLECTIONS_SECRETS_DESCRIPTION = "Whether the user can read secrets stored in named collections."
const CLICKHOUSE_USER_DATABASES_DESCRIPTION = "Databases the user is granted access to. All databases when omitted."
const CLICKHOUSE_USER_GRANTS_DESCRIPTION = "Grants applied to the user. Cannot be combined with `databases`, `access_management`, `named_collection_control` or `show_named_collections_secrets`."
const CLICKHOUSE_USER_PASSWORD_DESCRIPTION = "Credentials for the user."
const CLICKHOUSE_USER_PASSWORD_TYPE_DESCRIPTION = `Form the password digest is supplied in.

		Possible values:
		- "SHA256_HEX"
		- "DOUBLE_SHA1_HEX" (only for legacy MySQL clients; otherwise discouraged)
`
const CLICKHOUSE_USER_PASSWORD_ENC_VALUE_DESCRIPTION = "Encrypted password digest, in the form declared by `type`. Required when the user is created; omit it afterwards to keep the current password. Write-only: the API never returns it, so the value is kept from the configuration and never refreshed. It is sent only when it or `type` changes in the configuration, so a password changed outside Terraform stays in place until then. Altinity.Cloud requires passwords of at least 12 characters, but the API only receives the digest and cannot check it: validate the length before hashing."
const CLICKHOUSE_USER_PASSWORD_ENC_VALUE_DATA_SOURCE_DESCRIPTION = "Always null: the API never returns passwords."

const CLICKHOUSE_QUOTAS_DESCRIPTION = "Resource quotas users can be assigned to, keyed by quota name. A user's `quota` references the key."
const CLICKHOUSE_QUOTA_KEYED_BY_DESCRIPTION = `What the quota is counted per.

		Possible values:
		- "NONE"
		- "CLIENT_KEY"
		- "IP_ADDRESS"
		- "FORWARDED_IP_ADDRESS"
		- "NORMALIZED_QUERY_HASH"
`
const CLICKHOUSE_QUOTA_IPV4_PREFIX_BITS_DESCRIPTION = "IPv4 subnet prefix used with `IP_ADDRESS` or `FORWARDED_IP_ADDRESS`. 0-32."
const CLICKHOUSE_QUOTA_IPV6_PREFIX_BITS_DESCRIPTION = "IPv6 subnet prefix used with `IP_ADDRESS` or `FORWARDED_IP_ADDRESS`. 0-128."
const CLICKHOUSE_QUOTA_INTERVALS_DESCRIPTION = "Intervals the quota limits are measured over. Exactly one is currently supported."
const CLICKHOUSE_QUOTA_INTERVAL_DURATION_DESCRIPTION = "Length of the interval, in seconds."
const CLICKHOUSE_QUOTA_QUERIES_DESCRIPTION = "Maximum queries in the interval. Unlimited when omitted."
const CLICKHOUSE_QUOTA_QUERY_SELECTS_DESCRIPTION = "Maximum SELECT queries in the interval. Unlimited when omitted."
const CLICKHOUSE_QUOTA_QUERY_INSERTS_DESCRIPTION = "Maximum INSERT queries in the interval. Unlimited when omitted."
const CLICKHOUSE_QUOTA_ERRORS_DESCRIPTION = "Maximum queries that throw in the interval. Unlimited when omitted."
const CLICKHOUSE_QUOTA_RESULT_ROWS_DESCRIPTION = "Maximum rows returned in the interval. Unlimited when omitted."
const CLICKHOUSE_QUOTA_RESULT_BYTES_DESCRIPTION = "Maximum bytes returned in the interval. Unlimited when omitted."
const CLICKHOUSE_QUOTA_READ_ROWS_DESCRIPTION = "Maximum rows read from tables in the interval. Unlimited when omitted."
const CLICKHOUSE_QUOTA_READ_BYTES_DESCRIPTION = "Maximum bytes read from tables in the interval. Unlimited when omitted."
const CLICKHOUSE_QUOTA_WRITTEN_BYTES_DESCRIPTION = "Maximum bytes written to tables in the interval. Unlimited when omitted."
const CLICKHOUSE_QUOTA_EXECUTION_TIME_DESCRIPTION = "Maximum total query execution time in the interval, in seconds. Non-negative. Unlimited when omitted."
const CLICKHOUSE_QUOTA_FAILED_AUTH_DESCRIPTION = "Maximum consecutive failed authentication attempts. Unlimited when omitted."
const CLICKHOUSE_QUOTA_QUERIES_PER_HASH_DESCRIPTION = "Maximum queries per normalized query hash in the interval. Unlimited when omitted."
