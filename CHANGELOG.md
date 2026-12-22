# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.10.0](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.9.0...v0.10.0)
### Added
- New `clickhouse_clusters` and `clickhouse_keepers` attributes on `altinitycloud_env_aws`, `altinitycloud_env_aws_hosted` and `altinitycloud_env_gcp_hosted`: ClickHouse clusters and Keepers managed as maps keyed by name, with users, profiles, quotas, extra disks and `backup` per cluster. Clusters and Keepers created outside Terraform are left alone, and `terraform import` takes the ones listed in the ID (`<env>:clusters=a,b;keepers=k`). The data sources list every cluster and Keeper the API exposes. An apply that changes clusters or Keepers fails if the environment changed after the plan was made. See the new [ClickHouse clusters guide](docs/guides/clickhouse-clusters.md) [#292](https://github.com/Altinity/terraform-provider-altinitycloud/pull/292), [#323](https://github.com/Altinity/terraform-provider-altinitycloud/pull/323), [#296](https://github.com/Altinity/terraform-provider-altinitycloud/pull/296).

### Fixed
- Fix the VPC endpoint `service_name` descriptions on `altinitycloud_env_aws` and `altinitycloud_env_aws_hosted`: the format is `com.amazonaws.vpce.$region.$endpoint_service_id` [72b2121](https://github.com/Altinity/terraform-provider-altinitycloud/commit/72b2121).
- Fix the Azure and K8S examples that failed `terraform validate` [#322](https://github.com/Altinity/terraform-provider-altinitycloud/pull/322).

### Changed
- 🚨 [BREAKING CHANGE] `storage_classes` is now required on the `altinitycloud_env_k8s` resource, with at least one entry. Configurations that omit it (possible since v0.8.4) must declare it [#327](https://github.com/Altinity/terraform-provider-altinitycloud/pull/327).
- 🚨 [BREAKING CHANGE] `force_destroy`, `force_destroy_clusters`, `skip_deprovision_on_destroy` and `allow_delete_while_disconnected` are removed from every environment data source. They only drive resource deletion and were always null there [#313](https://github.com/Altinity/terraform-provider-altinitycloud/pull/313).
- The hosted environment docs warn that existing zones cannot be removed [#321](https://github.com/Altinity/terraform-provider-altinitycloud/pull/321).
- The `altinitycloud_env_gcp` docs state the `private_service_consumers` connection limit [#324](https://github.com/Altinity/terraform-provider-altinitycloud/pull/324).
- The `altinitycloud_env_gcp_hosted` Private Service Connect example is now complete [#328](https://github.com/Altinity/terraform-provider-altinitycloud/pull/328).
- Bump github.com/vektah/gqlparser/v2 to `2.5.67` [#336](https://github.com/Altinity/terraform-provider-altinitycloud/pull/336).

## [0.9.0](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.8.5...v0.9.0)
### Added
- New `altinitycloud_env_gcp_hosted` resource and data source, plus the `altinitycloud_env_gcp_hosted_status` data source, to manage Altinity-hosted GCP environments: `zones` by name, public load balancer, `private_service_consumers` and `private_service_connections`. The status data source exposes `private_service_attachment_uri` [#310](https://github.com/Altinity/terraform-provider-altinitycloud/pull/310).

### Fixed
- Fix the `altinitycloud_env_aws_hosted` data source failing every read with `mismatch between struct and object: timeouts` (broken since v0.8.0) [#310](https://github.com/Altinity/terraform-provider-altinitycloud/pull/310).
- `custom_domains` on `altinitycloud_env_aws_hosted` now shows the remote value after import instead of staying null, so an apply can't wipe domains it never displayed [#310](https://github.com/Altinity/terraform-provider-altinitycloud/pull/310).
- Fix the `load_balancers` `cross_zone` description on `altinitycloud_env_aws`: the default is `false`, not `true` [b41253d](https://github.com/Altinity/terraform-provider-altinitycloud/commit/b41253d).

## [0.8.5](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.8.4...v0.8.5)
### Added
- New `metrics_endpoint` and `datadog` attributes on the `altinitycloud_env_k8s` resource and data source, matching the other environments [#305](https://github.com/Altinity/terraform-provider-altinitycloud/pull/305).
- New `private_service_connections` attribute on the `altinitycloud_env_gcp` resource and data source: GCP service attachments (`name`, `target`, optional `alias`) reachable from the environment. Each `name` must be unique [#306](https://github.com/Altinity/terraform-provider-altinitycloud/pull/306).

### Fixed
- Fix `terraform apply` silently clearing the IAM roles ClickHouse workloads can assume on `altinitycloud_env_aws` and `altinitycloud_env_aws_hosted`. They are now exposed as the new `assumable_roles` attribute (`role_arn`) on both resources and their data sources. Roles configured outside Terraform now show up as a plan diff: declare them in `assumable_roles` to keep them [#309](https://github.com/Altinity/terraform-provider-altinitycloud/pull/309).

### Changed
- Bump github.com/hashicorp/terraform-plugin-sdk/v2 to `2.41.1` [#302](https://github.com/Altinity/terraform-provider-altinitycloud/pull/302).

## [0.8.4](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.8.3...v0.8.4)
### Added
- New `storage_classes` attribute on the `altinitycloud_env_k8s` resource and data source: the Kubernetes storage classes available to clusters and keepers. Setting them explicitly is recommended over relying on discovery from the Kubernetes cluster. Removing the attribute keeps the current list [#300](https://github.com/Altinity/terraform-provider-altinitycloud/pull/300).
- New `eks_access_entries` attribute on the `altinitycloud_env_aws` resource and data source: IAM principals (`principal_arn`) granted `ADMIN`, `READ_WRITE` or `READ_ONLY` access to the environment's EKS API. The list is authoritative [#291](https://github.com/Altinity/terraform-provider-altinitycloud/pull/291).

### Fixed
- Fix a provider crash when the API returns no environment for an existing resource (`altinitycloud_env_aws`, `_gcp`, `_azure`, `_k8s`, `_hcloud`): `Read` now removes the resource from state and `Delete` treats it as already deleted [#268](https://github.com/Altinity/terraform-provider-altinitycloud/pull/268).
- Bump google.golang.org/grpc to `1.83.2` to address an HTTP/2 DATA frame fragmentation OOM, an xDS server crash and an xDS RBAC header matching bypass [#297](https://github.com/Altinity/terraform-provider-altinitycloud/pull/297).

### Changed
- The `ZOOKEEPER` node group reservation is now documented as also covering ClickHouse Keeper [a2276ed](https://github.com/Altinity/terraform-provider-altinitycloud/commit/a2276ed).
- Bump github.com/hashicorp/terraform-exec to `0.26.0` [#299](https://github.com/Altinity/terraform-provider-altinitycloud/pull/299).
- Bump github.com/vektah/gqlparser/v2 to `2.5.64` [#298](https://github.com/Altinity/terraform-provider-altinitycloud/pull/298).
- Sync GraphQL SDK [cec2d08](https://github.com/Altinity/terraform-provider-altinitycloud/commit/cec2d08).

## [0.8.3](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.8.2...v0.8.3)
### Added
- New `mfa` attribute on every environment resource (`altinitycloud_env_aws`, `_gcp`, `_azure`, `_k8s`, `_hcloud`, `_aws_hosted`) and their data sources: `true` requires MFA confirmation for destructive operations on the environment (default `true`). It can be enabled on an existing environment, but cannot be disabled once enabled [#290](https://github.com/Altinity/terraform-provider-altinitycloud/pull/290).

### Changed
- Bump github.com/vektah/gqlparser/v2 to `2.5.37` [#289](https://github.com/Altinity/terraform-provider-altinitycloud/pull/289).

## [0.8.2](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.8.1...v0.8.2)
### Fixed
- Provider attributes that are not known until apply (e.g. `api_token` wired from a resource created in the same apply) are now rejected with an `Unknown Provider Configuration` error instead of being read as an empty string and silently falling back to the `ALTINITYCLOUD_API_TOKEN` / `ALTINITYCLOUD_API_URL` environment variables, authenticating against an unintended account [#271](https://github.com/Altinity/terraform-provider-altinitycloud/pull/271).
- Immutable-attribute errors now report the attribute path the plan modifier actually ran on, instead of a hand-written name that could drift from the schema or mislabel a reused attribute [#272](https://github.com/Altinity/terraform-provider-altinitycloud/pull/272).
- Bump golang.org/x/mod to `0.40.0` to address CVE-2026-56864, along with golang.org/x/net `0.58.0`, golang.org/x/crypto `0.55.0`, golang.org/x/text `0.41.0`, golang.org/x/sync `0.22.0`, golang.org/x/sys `0.47.0` and golang.org/x/tools `0.49.0` [#288](https://github.com/Altinity/terraform-provider-altinitycloud/pull/288).

### Changed
- `api_url` and `ca_crt` no longer appear in the provider's documented schema; they are internal knobs for dev and self-hosted control planes. Both still work in HCL [3345d72](https://github.com/Altinity/terraform-provider-altinitycloud/commit/3345d72).
- The `altinitycloud_env_aws_hosted` backups example now blocks public access on the backups bucket, and documents it [#284](https://github.com/Altinity/terraform-provider-altinitycloud/pull/284).
- The `altinitycloud_env_k8s` docs flag the EKS module's quickstart defaults (public API endpoint, no secrets encryption) so they are not copied into production as-is [#285](https://github.com/Altinity/terraform-provider-altinitycloud/pull/285).
- Sync GraphQL SDK [2ae5935](https://github.com/Altinity/terraform-provider-altinitycloud/commit/2ae5935).

## [0.8.1](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.8.0...v0.8.1)
### Fixed
- Document `node_type` on the attribute itself instead of on the `node_groups` list, so the accepted instance/VM/server types and the links to the cloud provider's size docs show up where they apply (all environments) [#278](https://github.com/Altinity/terraform-provider-altinitycloud/pull/278).
- Correct misleading log and error strings: `Unable generate certificate` in `altinitycloud_env_certificate` and `reading <cloud> env state source` in every environment data source [#281](https://github.com/Altinity/terraform-provider-altinitycloud/pull/281).
- Guard error formatting against a nil error, which panicked instead of returning an empty message [#269](https://github.com/Altinity/terraform-provider-altinitycloud/pull/269).

### Changed
- Altinity-hosted environments now say that the feature has to be enabled per account: a note on the `altinitycloud_env_aws_hosted` resource, data source and status pages, and the API's `hosted env management not enabled` rejection surfaced as a message pointing to Altinity support instead of the raw validation error [#282](https://github.com/Altinity/terraform-provider-altinitycloud/pull/282).

## [0.8.0](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.7.5...v0.8.0)
### Added
- New Altinity-hosted AWS environment: `altinitycloud_env_aws_hosted` resource plus `altinitycloud_env_aws_hosted` and `altinitycloud_env_aws_hosted_status` data sources. The environment runs in an Altinity-owned AWS account, so there is no cloud account of yours to connect. Supports `node_groups` (with `zone_ids`), `region`, `zone_ids`, `resource_prefix`, `kms_key_arn`, `backups`, `external_buckets`, `iceberg`, `endpoints`, `load_balancers`, `custom_domains`, `datadog`, `metrics_endpoint`, `maintenance_windows`, and the usual destroy guards (`force_destroy`, `force_destroy_clusters`, `skip_deprovision_on_destroy`, `allow_delete_while_disconnected`) [#265](https://github.com/Altinity/terraform-provider-altinitycloud/pull/265).
- Documentation for the hosted environment: public and VPC-endpoint setup examples, Iceberg, external buckets, backups and KMS, and an explanation of AWS availability zone **ids** (e.g. `use1-az1`) vs. zone names [90c4da6](https://github.com/Altinity/terraform-provider-altinitycloud/commit/90c4da6), [8badf12](https://github.com/Altinity/terraform-provider-altinitycloud/commit/8badf12).

### Fixed
- Fix `Value Conversion Error: mismatch between struct and object: Struct defines fields not found in object: timeouts` when reading any environment data source (`altinitycloud_env_aws`, `_gcp`, `_azure`, `_k8s`, `_hcloud`): the data sources reused the resource model, which carries the resource-only `timeouts` block. Regression in 0.6.0 [#263](https://github.com/Altinity/terraform-provider-altinitycloud/pull/263).
- Bump google.golang.org/grpc to `1.83.0` to address GHSA-hrxh-6v49-42gf [#266](https://github.com/Altinity/terraform-provider-altinitycloud/pull/266).

### Changed
- Bump github.com/hashicorp/terraform-plugin-log to `0.11.0` [#262](https://github.com/Altinity/terraform-provider-altinitycloud/pull/262).
- Bump github.com/stretchr/testify to `1.12.1` [#264](https://github.com/Altinity/terraform-provider-altinitycloud/pull/264), [#274](https://github.com/Altinity/terraform-provider-altinitycloud/pull/274).
- Bump github.com/hashicorp/terraform-exec to `0.25.3` [#275](https://github.com/Altinity/terraform-provider-altinitycloud/pull/275).

## [0.7.5](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.7.4...v0.7.5)
### Fixed
- Fix `inconsistent result after apply` on `load_balancers.public/internal.annotations` in k8s environments when annotations are not set: the provider returned an empty list where the plan had null (regression in 0.7.3).

## [0.7.4](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.7.2...v0.7.4)
Re-release of 0.7.3, whose checksums recorded by the Terraform Registry do not match its release artifacts, breaking `terraform init`. Do not use 0.7.3.

**Known issue:** k8s environments fail with `inconsistent result after apply` on `load_balancers.*.annotations` when annotations are not set; fixed in 0.7.5.

### Added
- Support customer-managed KMS keys in AWS environments: `kms_key_arn` at the environment level (encrypts Altinity-provisioned data buckets and EBS volumes) and per bucket in `external_buckets` [#236](https://github.com/Altinity/terraform-provider-altinitycloud/pull/236).
- Validation rejecting duplicate bucket names in `external_buckets` [778c009](https://github.com/Altinity/terraform-provider-altinitycloud/commit/778c009).
- Documentation: external S3 buckets usage example and clarify Cloud Connect module requirement [#253](https://github.com/Altinity/terraform-provider-altinitycloud/pull/253).

### Fixed
- Fix perpetual drift (`inconsistent result after apply`) caused by the API returning list fields in a different order than configured; provider now preserves user-defined ordering for node groups, maintenance windows, endpoints, peering connections, tags/labels, external buckets, wireguard peers, and Iceberg catalogs/watches across all environments [#244](https://github.com/Altinity/terraform-provider-altinitycloud/pull/244).
- Fix perpetual drift when the API returns `zones` inside a node group in a different order than configured; provider now preserves user-defined zone ordering [#256](https://github.com/Altinity/terraform-provider-altinitycloud/pull/256).
- Fix k8s node groups with the same `node_type` but different names being matched by type instead of name, corrupting selectors and tolerations after apply [#244](https://github.com/Altinity/terraform-provider-altinitycloud/pull/244).
- Fix not-found and conflict detection (e.g. a deleted resource not detected as gone on refresh) when a GraphQL error path contains a list index [#244](https://github.com/Altinity/terraform-provider-altinitycloud/pull/244).
- Fix provider panic in env status data sources when the environment is deleted during the status poll [#244](https://github.com/Altinity/terraform-provider-altinitycloud/pull/244).
- Fix `nat` exposed as a writable attribute in the AWS env status data source; it is read-only [#244](https://github.com/Altinity/terraform-provider-altinitycloud/pull/244).
- Check diagnostics before persisting state in env Create/Update so a failed response conversion no longer saves partial state [#244](https://github.com/Altinity/terraform-provider-altinitycloud/pull/244).

### Changed
- GraphQL client retry logic now skips non-idempotent mutations, replays the request body on retry (previously retried with an empty body), and classifies retryable errors by HTTP status / transport error instead of response body substring matching [#244](https://github.com/Altinity/terraform-provider-altinitycloud/pull/244).
- Sync GraphQL SDK [b73a8b7](https://github.com/Altinity/terraform-provider-altinitycloud/commit/b73a8b7), [aee7de6](https://github.com/Altinity/terraform-provider-altinitycloud/commit/aee7de6).
- Bump github.com/vektah/gqlparser/v2 to `2.5.36` [#255](https://github.com/Altinity/terraform-provider-altinitycloud/pull/255).
- Bump github.com/hashicorp/terraform-exec to `0.25.2` [#248](https://github.com/Altinity/terraform-provider-altinitycloud/pull/248).
- Bump golang.org/x/crypto to `0.52.0` [#257](https://github.com/Altinity/terraform-provider-altinitycloud/pull/257).
- Bump golang.org/x/net to `0.55.0` [#258](https://github.com/Altinity/terraform-provider-altinitycloud/pull/258).

## [0.7.3](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.7.2...v0.7.3)
**Broken release — do not use.** The Terraform Registry checksums for this version do not match the published artifacts, so `terraform init` fails. Use [0.7.4](https://github.com/Altinity/terraform-provider-altinitycloud/releases/tag/v0.7.4) instead, which is identical.

## [0.7.2](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.7.1...v0.7.2)
### Fixed
- Fix `inconsistent result after apply` on `spec_revision` during env updates [#243](https://github.com/Altinity/terraform-provider-altinitycloud/pull/243).

## [0.7.1](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.7.0...v0.7.1)
### Fixed
- Fix value conversion crash during config validation when a nested attribute (e.g. `backups`) holds an unknown value, such as via `try()` over a not-yet-known local [#242](https://github.com/Altinity/terraform-provider-altinitycloud/pull/242).

## [0.7.0](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.6.1...v0.7.0)
### Added
- Support `custom_domains` configuration [#239](https://github.com/Altinity/terraform-provider-altinitycloud/pull/239).
- Datadog agent support across all environments (except BYOK) [#238](https://github.com/Altinity/terraform-provider-altinitycloud/pull/238).
- Retry interceptor for transient errors in the GraphQL client [2d1fe82](https://github.com/Altinity/terraform-provider-altinitycloud/commit/2d1fe82).
- Support `tags` in `altinitycloud_env_gcp` [#225](https://github.com/Altinity/terraform-provider-altinitycloud/pull/225).
- Slack support message in Client Error diagnostics [#223](https://github.com/Altinity/terraform-provider-altinitycloud/pull/223).

### Fixed
- Fix unknown value crash on `metrics_endpoint` create [#241](https://github.com/Altinity/terraform-provider-altinitycloud/pull/241).
- Surface network errors in `FormatError` [bb7d027](https://github.com/Altinity/terraform-provider-altinitycloud/commit/bb7d027).
- Add `RequiresReplace` plan modifier to certificate `env_name` [c11c9fa](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c11c9fa).
- Add warning diagnostic on Certificate and Secret Delete [4017081](https://github.com/Altinity/terraform-provider-altinitycloud/commit/4017081).
- Propagate context in `Encrypt()` instead of `context.Background()` [25dde0a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/25dde0a).
- Update hc-install to fix expired GPG key during doc generation [58d892b](https://github.com/Altinity/terraform-provider-altinitycloud/commit/58d892b).
- Add workflow permissions to fix code scanning alert [#217](https://github.com/Altinity/terraform-provider-altinitycloud/pull/217).
- Truncate HTTP error bodies and strip query from URLs in SDK errors [256dc3e](https://github.com/Altinity/terraform-provider-altinitycloud/commit/256dc3e).
- Make computed nested lists explicit in AWS env status schema [d4316a7](https://github.com/Altinity/terraform-provider-altinitycloud/commit/d4316a7).
- Retry env delete polling on transient API errors [1442ca8](https://github.com/Altinity/terraform-provider-altinitycloud/commit/1442ca8).

### Changed
- Add more feedback to error messages [ad7e3b8](https://github.com/Altinity/terraform-provider-altinitycloud/commit/ad7e3b8).
- Add explicit zones to node groups via shared local in examples [b532efb](https://github.com/Altinity/terraform-provider-altinitycloud/commit/b532efb).
- Bump Go to `1.26.2` [c297ff2](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c297ff2).
- Sync GraphQL SDK and docs [0156d59](https://github.com/Altinity/terraform-provider-altinitycloud/commit/0156d59), [cb2888d](https://github.com/Altinity/terraform-provider-altinitycloud/commit/cb2888d).
- Add `agents.md` [6fd1a47](https://github.com/Altinity/terraform-provider-altinitycloud/commit/6fd1a47).
- Bump github.com/hashicorp/terraform-plugin-sdk/v2 [#231](https://github.com/Altinity/terraform-provider-altinitycloud/pull/231).
- Bump github.com/hashicorp/terraform-plugin-docs [#230](https://github.com/Altinity/terraform-provider-altinitycloud/pull/230).
- Bump github.com/hashicorp/terraform-plugin-testing [#229](https://github.com/Altinity/terraform-provider-altinitycloud/pull/229).

## [0.6.1](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.6.0...v0.6.1)
### Fixed
- Fix typo "matchs" -> "matches" in AWS env status log [cddaae2](https://github.com/Altinity/terraform-provider-altinitycloud/commit/cddaae2).
- Rename misleading `nonDisconnected` variable to `blockingErrors` in env status wait loop [cddaae2](https://github.com/Altinity/terraform-provider-altinitycloud/commit/cddaae2).
- Fix nil pointer dereference in `IsNotFoundError` and `IsActiveClustersError` when called with nil error [34cdbd6](https://github.com/Altinity/terraform-provider-altinitycloud/commit/34cdbd6).
- Add unit tests for `IsNotFoundError` and `IsActiveClustersError` [34cdbd6](https://github.com/Altinity/terraform-provider-altinitycloud/commit/34cdbd6).
- Fix swapped load balancer description constants in docs [4ff8839](https://github.com/Altinity/terraform-provider-altinitycloud/commit/4ff8839).
- Remove double space in delete status error message [c35554d](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c35554d).
- Mark `hcloud_token_enc` as Sensitive [7391dd2](https://github.com/Altinity/terraform-provider-altinitycloud/commit/7391dd2).
- Use datasource schema types for `peering_connections` in AWS env status [98c90ba](https://github.com/Altinity/terraform-provider-altinitycloud/commit/98c90ba).
- Fail hard on invalid `ca_crt` instead of falling back to system CAs [a0fb131](https://github.com/Altinity/terraform-provider-altinitycloud/commit/a0fb131).
- Remove duplicate diagnostics append in Certificate and Secret Read [2f688cc](https://github.com/Altinity/terraform-provider-altinitycloud/commit/2f688cc).
- Handle unknown plan values in immutable modifiers [ff2fc90](https://github.com/Altinity/terraform-provider-altinitycloud/commit/ff2fc90).

## [0.6.0](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.5.2...v0.6.0)
### Added
- Documentation: "Asynchronous Provisioning" section in provider index, "Cloud Connect" sections in all environment resource docs, and clarify expected DISCONNECTED status during first provisioning [52bf7bb](https://github.com/Altinity/terraform-provider-altinitycloud/commit/52bf7bb).
- Documentation: "Deprovision / Destroy" section in all environment resources, "Troubleshooting" and "Support" sections in provider index [35663a9](https://github.com/Altinity/terraform-provider-altinitycloud/commit/35663a9).
- User-configurable delete timeouts for all environment resources [#220](https://github.com/Altinity/terraform-provider-altinitycloud/pull/220).
- Real-time TTY progress output for env status polling [9b506d3](https://github.com/Altinity/terraform-provider-altinitycloud/commit/9b506d3).
- Support `metrics_endpoint` in all BYOC environments [5737183](https://github.com/Altinity/terraform-provider-altinitycloud/commit/5737183).
- Immutable plan modifiers for `nat`, `cloud_connect` (AWS) and `distribution` (K8S) attributes [163a776](https://github.com/Altinity/terraform-provider-altinitycloud/commit/163a776), [bdea43f](https://github.com/Altinity/terraform-provider-altinitycloud/commit/bdea43f).
- RFC 1918 private range validation for VPC CIDR [a9f7728](https://github.com/Altinity/terraform-provider-altinitycloud/commit/a9f7728), [f13db1a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/f13db1a).
- Sanity test workflow triggered on release [#205](https://github.com/Altinity/terraform-provider-altinitycloud/pull/205).

### Fixed
- Prevent immutable modifier bypass when Optional field removed from config [948f086](https://github.com/Altinity/terraform-provider-altinitycloud/commit/948f086).
- Prevent nil pointer and index panics in `Decrypt()` [1979daa](https://github.com/Altinity/terraform-provider-altinitycloud/commit/1979daa).
- Use `appliedSpecRevision` to distinguish expected DISCONNECTED (never provisioned) from real disconnection errors in status wait loop and delete flow [416c882](https://github.com/Altinity/terraform-provider-altinitycloud/commit/416c882).
- Mark `env_secret` value and `api_token` as sensitive [7821136](https://github.com/Altinity/terraform-provider-altinitycloud/commit/7821136), [55c748e](https://github.com/Altinity/terraform-provider-altinitycloud/commit/55c748e).
- Handle `K8S_DISCONNECTED` status in wait loop and delete checks [df3d8c9](https://github.com/Altinity/terraform-provider-altinitycloud/commit/df3d8c9).
- Remove broken import support from `env_secret` and `env_certificate` [16d1134](https://github.com/Altinity/terraform-provider-altinitycloud/commit/16d1134).
- Prevent `WaitForDeletion` from hanging when no MFA and no pendingDelete [742c245](https://github.com/Altinity/terraform-provider-altinitycloud/commit/742c245).
- Remove PEM content from error messages in `crypto.Encrypt` [096069a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/096069a).
- Sync full state from API in K8S Update [4e35941](https://github.com/Altinity/terraform-provider-altinitycloud/commit/4e35941).
- Add `allow_delete_while_disconnected` to ImportState [290924e](https://github.com/Altinity/terraform-provider-altinitycloud/commit/290924e).
- Use correct GCS bucket name in K8S `logsToModel` [11a923d](https://github.com/Altinity/terraform-provider-altinitycloud/commit/11a923d).
- Prevent nil dereference in K8S logs using `StringPointerValue` [ea9070d](https://github.com/Altinity/terraform-provider-altinitycloud/commit/ea9070d).
- Export `WireguardPeers` struct fields for tfsdk reflection [f80e043](https://github.com/Altinity/terraform-provider-altinitycloud/commit/f80e043).
- Guard `ElementsAs` calls against null/unknown values in list/set fields [b7a6abf](https://github.com/Altinity/terraform-provider-altinitycloud/commit/b7a6abf), [a723ce5](https://github.com/Altinity/terraform-provider-altinitycloud/commit/a723ce5).
- Remove `custom_s3_table_bucket_arn` from AWS iceberg example (attribute removed in schema simplification) [c6bebf7](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c6bebf7).
- Fix GCP peering example: `load_balancers.private` -> `internal`, `peering_connections` from object to list [c6bebf7](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c6bebf7).
- Fix Azure status data source example using AWS resources instead of Azure.
- Fix HCloud status data source example referencing GCP resources instead of HCloud.

### Changed
- Rename `inmutable` -> `immutable` plan modifiers and remove unused `required_if_sibling_value` validator [aae1481](https://github.com/Altinity/terraform-provider-altinitycloud/commit/aae1481).
- Extract `ValidateForceDestroy` helper and use `FormatError` in delete flow [e390fa0](https://github.com/Altinity/terraform-provider-altinitycloud/commit/e390fa0).
- Improved validation and error messages across all resources and data sources [be3e2e4](https://github.com/Altinity/terraform-provider-altinitycloud/commit/be3e2e4), [e629745](https://github.com/Altinity/terraform-provider-altinitycloud/commit/e629745).
- Simplify AWS iceberg schema [#210](https://github.com/Altinity/terraform-provider-altinitycloud/pull/210).
- Bump Go to `1.25.4` [55091d0](https://github.com/Altinity/terraform-provider-altinitycloud/commit/55091d0).
- Bump github.com/hashicorp/terraform-plugin-framework to `1.19.0` [#211](https://github.com/Altinity/terraform-provider-altinitycloud/pull/211).
- Bump github.com/hashicorp/terraform-plugin-go [#207](https://github.com/Altinity/terraform-provider-altinitycloud/pull/207).
- Bump github.com/cloudflare/circl to `1.6.3` [#216](https://github.com/Altinity/terraform-provider-altinitycloud/pull/216).
- Bump google.golang.org/grpc to `1.79.3` [#215](https://github.com/Altinity/terraform-provider-altinitycloud/pull/215).
- Bump actions/setup-go to `6.3.0` [#208](https://github.com/Altinity/terraform-provider-altinitycloud/pull/208).
- Bump goreleaser/goreleaser-action to `7.0.0` [#206](https://github.com/Altinity/terraform-provider-altinitycloud/pull/206).

## [0.5.2](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.5.1...v0.5.2)
### Fixed
- Revert `metricsEndpoint` from SDK until is fully supported by the API [25d6200](https://github.com/Altinity/terraform-provider-altinitycloud/commit/25d6200).

## [0.5.1](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.5.0...v0.5.1)
### Fixed
- Revert support `metrics_endpoint` from schema until is fully supported by the API [20fea37](https://github.com/Altinity/terraform-provider-altinitycloud/commit/20fea37).

## [0.5.0](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.27...v0.5.0)
### Added
- Support for `metrics_endpoint` in all environment resources [e9ce14a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/e9ce14a).
- Support for `eks_logging` and `dge_proxy_api_gateway` in AWS environments [15bbe68](https://github.com/Altinity/terraform-provider-altinitycloud/commit/15bbe68).
- Support for `iceberg` in AWS environments [54eca42](https://github.com/Altinity/terraform-provider-altinitycloud/commit/54eca42).
- Add `aws_resource` to `altinitycloud_env_aws` data sources [80cb34f](https://github.com/Altinity/terraform-provider-altinitycloud/commit/80cb34f).

### Changed
- Sync and update latest GraphQL schema [9ecaab2](https://github.com/Altinity/terraform-provider-altinitycloud/commit/9ecaab2).
- Bump github.com/hashicorp/terraform-plugin-framework to `1.17.0` [#200](https://github.com/Altinity/terraform-provider-altinitycloud/pull/200).
- Bump github.com/hashicorp/terraform-plugin-testing to `1.14.0` [#199](https://github.com/Altinity/terraform-provider-altinitycloud/pull/199).
- Update test cases for AWS environment model [4fcaf13](https://github.com/Altinity/terraform-provider-altinitycloud/commit/4fcaf13).

## [0.4.27](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.26...v0.4.27)
### Added
- Add new `roles/iam.roleAdmin` required permission to GCP environment examples [b33481c](https://github.com/Altinity/terraform-provider-altinitycloud/commit/b33481c).

## [0.4.26](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.25...v0.4.26)
### Changed
- Implement default transport configuration for all SDK HTTP client [889d662](https://github.com/Altinity/terraform-provider-altinitycloud/commit/889d662).

## [0.4.25](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.24...v0.4.25)
### Changed
- Bump github.com/hashicorp/terraform-plugin-log to `0.10.0` [#192](https://github.com/Altinity/terraform-provider-altinitycloud/pull/192).

### Fixed
- Support for proxy configuration on SDK HTTP client [83c76a2](https://github.com/Altinity/terraform-provider-altinitycloud/commit/83c76a2).

## [0.4.24](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.23...v0.4.24)
### Added
- Add docs example for AWS environment with Permission Boundaries [8b73c2d](https://github.com/Altinity/terraform-provider-altinitycloud/commit/8b73c2d).

## [0.4.23](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.22...v0.4.23)

### Added
- Support for custom backup bucket in AWS environments [871b89c](https://github.com/Altinity/terraform-provider-altinitycloud/commit/871b89c).

### Changed
- Bump github.com/hashicorp/terraform-plugin-framework to `1.16.1` [#185](https://github.com/Altinity/terraform-provider-altinitycloud/pull/185).
- Bump github.com/hashicorp/terraform-plugin-docs to `0.24.0` [#187](https://github.com/Altinity/terraform-provider-altinitycloud/pull/187).
- Bump github.com/hashicorp/terraform-plugin-framework-validators to `0.19.0` [#186](https://github.com/Altinity/terraform-provider-altinitycloud/pull/186).
- Sync and update latest GraphQL schema [bb76d58](https://github.com/Altinity/terraform-provider-altinitycloud/commit/bb76d58).

### Fixed
- Preserve API response while ordering AWS tags [c665175](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c665175).

## [0.4.22](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.21...v0.4.22)
### Added
- Support for cross region VPCE [0ac549a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/0ac549a).

### Changed
- Improve README format and add issue template [ef4e78b](https://github.com/Altinity/terraform-provider-altinitycloud/commit/ef4e78b).
- Bump github.com/hashicorp/terraform-plugin-docs to `0.23.0` [#184](https://github.com/Altinity/terraform-provider-altinitycloud/pull/184).
- Bump github.com/hashicorp/terraform-plugin-framework to `1.16.0` [#182](https://github.com/Altinity/terraform-provider-altinitycloud/pull/182).
- Sync and update latest GraphQL schema [7e52333](https://github.com/Altinity/terraform-provider-altinitycloud/commit/7e52333).

## [0.4.21](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.20...v0.4.21)
### Fixed
- Do not allow empty strings on `hcloud_token_enc` property [10f1676](https://github.com/Altinity/terraform-provider-altinitycloud/commit/10f1676).
- Do not keep looping data source status when other error than `DISCONNECTED` is returned [6d81b92](https://github.com/Altinity/terraform-provider-altinitycloud/commit/6d81b92).
- Add missing validations and descriptions to `altinitycloud_env_secret` and `altinitycloud_env_certificate` resources [14caf21](https://github.com/Altinity/terraform-provider-altinitycloud/commit/14caf21).
- Add missing spec revision to `altinitycloud_env_*` data sources [c4faf74](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c4faf74).


### Changed
- Improve env status data sources comment in examples [52c2b9b](https://github.com/Altinity/terraform-provider-altinitycloud/commit/52c2b9b).

## [0.4.20](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.19...v0.4.20)
### Changed
- Bump github.com/stretchr/testify to `1.11.1` [#180](https://github.com/Altinity/terraform-provider-altinitycloud/pull/180).
- Sync GraphQL schema with the latest version [9908bf2](https://github.com/Altinity/terraform-provider-altinitycloud/commit/9908bf2).

### Fixed
- Send `external_buckets` property when updating `altinitycloud_env_aws` resource [fa65c22](https://github.com/Altinity/terraform-provider-altinitycloud/commit/fa65c22).
- Fix `altinitycloud_env_aws` output peering example [d019a43](https://github.com/Altinity/terraform-provider-altinitycloud/commit/d019a43).

## [0.4.19](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.18...v0.4.19)
### Added
- Add `external_buckets` property to `altinitycloud_env_aws` resource [1611f0f](https://github.com/Altinity/terraform-provider-altinitycloud/commit/1611f0f).

## [0.4.18](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.17...v0.4.18)

### Added
- Add test cases for `altinitycloud_env_status` models [99c0206](https://github.com/Altinity/terraform-provider-altinitycloud/commit/99c0206).

### Changed
- Bump github.com/hashicorp/terraform-plugin-testing to `1.13.3` [#176](https://github.com/Altinity/terraform-provider-altinitycloud/pull/176).
- Bump github.com/hashicorp/terraform-plugin-testing to `1.15.1` [#173](https://github.com/Altinity/terraform-provider-altinitycloud/pull/173).
- Bump github.com/hashicorp/terraform-plugin-docs to `0.22.0` [#172](https://github.com/Altinity/terraform-provider-altinitycloud/pull/172).
- Bump github.com/Yamashou/gqlgenc to `0.33.0` [#171](https://github.com/Altinity/terraform-provider-altinitycloud/pull/171).
- Sync GraphQL schema with the latest version [2c8002a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/2c8002a).
- Update docs for AWS peering and VPC endpoint examples [457e209](https://github.com/Altinity/terraform-provider-altinitycloud/commit/457e209).

### Fixed
- Update docs distribution on k8s GKE example [30a094e](https://github.com/Altinity/terraform-provider-altinitycloud/commit/30a094e).
- Update zone names in `altinitycloud_gcp_env` resource examples [6217068](https://github.com/Altinity/terraform-provider-altinitycloud/commit/6217068).
- Preserve API response while reordering `node_groups` and `zones` properties [f1e9256](https://github.com/Altinity/terraform-provider-altinitycloud/commit/f1e9256).

## [0.4.17](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.16...v0.4.17)
### Fixed
- Allow `hcloud_token_enc` to be updated [4cbed8a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/4cbed8a).

## [0.4.16](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.15...v0.4.16)
### Added
- Add network peering example for GCP environments in docs [c07765e](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c07765e).

## [0.4.15](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.14...v0.4.15)
### Changed
- Bump github.com/hashicorp/terraform-plugin-framework-validators to `0.21.0` [#163](https://github.com/Altinity/terraform-provider-altinitycloud/pull/163).
- Bump github.com/hashicorp/terraform-plugin-go to `0.28.0` [#167](https://github.com/Altinity/terraform-provider-altinitycloud/pull/167).
- Bump github.com/hashicorp/terraform-plugin-testing to `1.13.1` [#168](https://github.com/Altinity/terraform-provider-altinitycloud/pull/168).
- Bump github.com/hashicorp/terraform-plugin-framework to `1.15.0` [#164](https://github.com/Altinity/terraform-provider-altinitycloud/pull/164).
- Update Altinity and AWS links in docs [#159](https://github.com/Altinity/terraform-provider-altinitycloud/pull/159).

### Fixed
- Fix `node_groups` schema to use `list` instead of `set` [61c9bde](https://github.com/Altinity/terraform-provider-altinitycloud/commit/61c9bde).

## [0.4.14](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.13...v0.4.14)
### Added
- Support for AWS Permissions Boundary [d153753f](https://github.com/Altinity/terraform-provider-altinitycloud/commit/d153753f).


## [0.4.13](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.12...v0.4.13)
### Changed
- Sync GraphQL schema with the latest version [e35def2](https://github.com/Altinity/terraform-provider-altinitycloud/commit/e35def2).

### Fixed
- Keep `zones` and `locations` properties in sync with the API response order [#4820ba0](https://github.com/Altinity/terraform-provider-altinitycloud/commit/4820ba0).

## [0.4.12](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.11...v0.4.12)
### Fixed
- Handle `DISCONNECTED` status  on all env status data sources [#1e7474b](https://github.com/Altinity/terraform-provider-altinitycloud/commit/1e7474b).


## [0.4.11](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.10...v0.4.11)
### Changed
- Bump github.com/hashicorp/terraform-plugin-docs to `0.21.0` [#149](https://github.com/Altinity/terraform-provider-altinitycloud/pull/149).
- Bump golangci/golangci-lint-action to `6.5.0` and update linter settings [#145](https://github.com/Altinity/terraform-provider-altinitycloud/pull/145).
- Bump github.com/Yamashou/gqlgenc to `0.31.0` [#148](https://github.com/Altinity/terraform-provider-altinitycloud/pull/148).
- Bump github.com/hashicorp/terraform-plugin-framework-validators to `0.17.0` [#146](https://github.com/Altinity/terraform-provider-altinitycloud/pull/146).
- Bump github.com/hashicorp/terraform-plugin-framework to `0.14.1` [#147](https://github.com/Altinity/terraform-provider-altinitycloud/pull/147).

### Fixed
- Add missing `private_dns` property to `altinitycloud_env_aws` schema [#383e8f8](https://github.com/Altinity/terraform-provider-altinitycloud/commit/383e8f8).

## [0.4.10](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.9...v0.4.10)
### Added
- Support peering connection on GCP environments [#f234d07](https://github.com/Altinity/terraform-provider-altinitycloud/commit/f234d07).
- Support private service consumers on GCP environments [#34e6d19](https://github.com/Altinity/terraform-provider-altinitycloud/commit/34e6d19).

### Changed
- Bump github.com/Yamashou/gqlgenc to `0.30.3` [#139](https://github.com/Altinity/terraform-provider-altinitycloud/pull/139).
- Bump github.com/hashicorp/terraform-plugin-go to `0.26.0` [#138](https://github.com/Altinity/terraform-provider-altinitycloud/pull/138).

## [0.4.9](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.8...v0.4.9)
### Fixed
- Rollback [#0655c4a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/0655c4a) which caused a inconsestency on envs creation [#fdb23d7](https://github.com/Altinity/terraform-provider-altinitycloud/commit/fdb23d7).

## [0.4.8](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.7...v0.4.8)
> ⚠️ Skip this version since it introuced a bug with inconsistency results during envs creation. Use `v0.4.9` instead.

### Changed
- Update docs to use `ccx23` as hcloud default for clickhouse nodes [#d0e0ba5](https://github.com/Altinity/terraform-provider-altinitycloud/commit/d0e0ba5).

### Fixed
- Remove `computed` from node group `zones/location` properties on environments [#0655c4a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/0655c4a)

## [0.4.7](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.6...v0.4.7)
### Changed
- Update docs to use `ccx21` as hcloud default for clickhouse nodes [#e67a77f](https://github.com/Altinity/terraform-provider-altinitycloud/commit/e67a77f).

## [0.4.6](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.5...v0.4.6)
### Added
- Allow delete disconnected environments using `allow_delete_while_disconnected` [#01e5bcc](https://github.com/Altinity/terraform-provider-altinitycloud/commit/01e5bcc).

### Changed
- Bump github.com/Yamashou/gqlgenc to `0.30.2` [#135](https://github.com/Altinity/terraform-provider-altinitycloud/pull/135).

## [0.4.5](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.4...v0.4.5)
### Added
- Add `nat` property to enable AWS NAT Gateway on AWS envs [#e2ade63](https://github.com/Altinity/terraform-provider-altinitycloud/commit/e2ade63).

### Changed
- 🚨 [BREAKING CHANGE] Deprecate `number_of_zones` from all env resources [#0f07c7a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/0f07c7a).
- Bump github.com/hashicorp/terraform-plugin-framework-validators to `0.16.0` [#128](https://github.com/Altinity/terraform-provider-altinitycloud/pull/128).
- Bump github.com/Yamashou/gqlgenc to `0.28.2` [#132](https://github.com/Altinity/terraform-provider-altinitycloud/pull/132).

## [0.4.4](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.3...v0.4.4)
### Fixed
- Sort k8s environments `node_groups.selector` after API responses to match script order [#cb3be84](https://github.com/Altinity/terraform-provider-altinitycloud/commit/cb3be84).
- Sort k8s environments `node_groups.tolerations` after API responses to match script order [#c7b409f](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c7b409f).

## [0.4.3](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.2...v0.4.3)
### Changed
- Remove `force_destroy` from hcloud examples [#ab6a199](https://github.com/Altinity/terraform-provider-altinitycloud/commit/ab6a199).
- Bump github.com/Yamashou/gqlgenc to `0.27.3` [#126](https://github.com/Altinity/terraform-provider-altinitycloud/pull/126).

### Fixed
- Make node group zones property required for k8s environments [#a3e6149](https://github.com/Altinity/terraform-provider-altinitycloud/commit/a3e6149).

## [0.4.2](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.1...v0.4.2)
### Changed
- Bump github.com/hashicorp/terraform-plugin-docs to `0.20.1` [#122](https://github.com/Altinity/terraform-provider-altinitycloud/pull/122).
- Bump github.com/Yamashou/gqlgenc to `0.26.2` [#120](https://github.com/Altinity/terraform-provider-altinitycloud/pull/120).
- Add deprecation notice to `number_of_zones` environments property (it will be removed in future versions) [#15243a4](https://github.com/Altinity/terraform-provider-altinitycloud/commit/15243a4).

### Fixed
- Sort environments `node_groups` after API responses to match script order [#318164a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/318164a).

## [0.4.1](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.4.0...v0.4.1)
### Changed
- 🚨 [BREAKING CHANGE] Rename `altinitycloud_secret` to `altinitycloud_env_secret` [#03c38db](https://github.com/Altinity/terraform-provider-altinitycloud/commit/03c38db).

## [0.4.0](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.3.1...v0.4.0)
### Added
- Support for HCloud environments [#117](https://github.com/Altinity/terraform-provider-altinitycloud/pull/117).
- New encryption `altinitycloud_secret` resource and crypto SDK package [#115](https://github.com/Altinity/terraform-provider-altinitycloud/pull/115).
- Documentation and examples for HCloud [ac9a6d2](https://github.com/Altinity/terraform-provider-altinitycloud/commit/ac9a6d2).

### Changed
- Bump github.com/hashicorp/terraform-plugin-testing to `0.11.1` [#118](https://github.com/Altinity/terraform-provider-altinitycloud/pull/118).
- Re-arrange k8s environment examples [a372128](https://github.com/Altinity/terraform-provider-altinitycloud/commit/a372128).
- New user-agent format [2e82254](https://github.com/Altinity/terraform-provider-altinitycloud/commit/2e82254).
- Improve `skip_deprovision_on_destroy` property description [be4e7b7](https://github.com/Altinity/terraform-provider-altinitycloud/commit/be4e7b7).

### Fixed
- Improve "disconnected" error message while deleting envs [aa38c53](https://github.com/Altinity/terraform-provider-altinitycloud/commit/aa38c53).
- Don't allow empty strings on node group names [c6c71a7](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c6c71a7).

## [0.3.1](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.3.0...v0.3.1)
### Added
- Add example of BYOK with AWS EKS cluster using Altinity's Terraform module for BYOK on EKS [45ed7a5](https://github.com/Altinity/terraform-provider-altinitycloud/commit/45ed7a5)\
- Add support to `PrivateDNS` on `altinitycloud_env_aws` VPC endpoints [598bf7e](https://github.com/Altinity/terraform-provider-altinitycloud/commit/598bf7e)

### Changed
- Allow deletion of environment while disconnected if it's using `skip_deprovision_on_destroy` property [3b911de](https://github.com/Altinity/terraform-provider-altinitycloud/commit/3b911de)
- Bump github.com/Yamashou/gqlgenc to `0.26.1` [#114](https://github.com/Altinity/terraform-provider-altinitycloud/pull/114).
- Bump github.com/hashicorp/terraform-plugin-docs to `0.20.0` [#112](https://github.com/Altinity/terraform-provider-altinitycloud/pull/112).

## [0.3.0](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.2.8...v0.3.0)
### Added
- Upgrade to go 1.22 [4f85ceb](https://github.com/Altinity/terraform-provider-altinitycloud/commit/4f85ceb)
- Add 5m MFA timeout when deleting environments [0909241](https://github.com/Altinity/terraform-provider-altinitycloud/commit/0909241).
- Support error messages in environment status data sources [9ec8a64](https://github.com/Altinity/terraform-provider-altinitycloud/commit/9ec8a64).
- Do not allow environment deletion when env is disconnected [db5f17e](https://github.com/Altinity/terraform-provider-altinitycloud/commit/db5f17e).

### Changed
- Add new environment base resource to make env resources more DRY [ee2639a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/ee2639a).
- Add default "state-only" values when importing environments [e4e4880](https://github.com/Altinity/terraform-provider-altinitycloud/commit/e4e4880).
- Sync GraphQL schema with the latest version [c7babdc](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c7babdc).
- Bump github.com/Yamashou/gqlgenc to `0.25.4` [#109](https://github.com/Altinity/terraform-provider-altinitycloud/pull/109).
- Bump github.com/hashicorp/terraform-plugin-framework-validators to `0.15.0` [#110](https://github.com/Altinity/terraform-provider-altinitycloud/pull/110).
- Bump github.com/hashicorp/terraform-plugin-framework to `0.12.0` [#93](https://github.com/Altinity/terraform-provider-altinitycloud/pull/93).


### Fixed
- Fix `aws_account_id` regex validation [d924ab2](https://github.com/Altinity/terraform-provider-altinitycloud/commit/d924ab2).
- Set environment ID when reading them [8c3628e](https://github.com/Altinity/terraform-provider-altinitycloud/commit/8c3628e).


## [0.2.8](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.2.7...v0.2.8)

### Added
- Friendly error message when deleting env with active clusters [6a4f437](https://github.com/Altinity/terraform-provider-altinitycloud/commit/6a4f437).

### Changed
- Bump github.com/hashicorp/terraform-plugin-framework to `1.11.0` [#87](https://github.com/Altinity/terraform-provider-altinitycloud/pull/87).
- Bump github.com/hashicorp/terraform-plugin-testing to `1.10.0` [#84](https://github.com/Altinity/terraform-provider-altinitycloud/pull/84).
- Bump github.com/Yamashou/gqlgenc to `0.24.0` [#88](https://github.com/Altinity/terraform-provider-altinitycloud/pull/88).
- Sync GraphQL schema with the latest version [c26a7e9](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c26a7e9).
- Add resource force-replacement warning to the `name` property on environment resources [4a6c731](https://github.com/Altinity/terraform-provider-altinitycloud/commit/4a6c731).
- Don't allow to set empty region on environment resources [86ae9da](https://github.com/Altinity/terraform-provider-altinitycloud/commit/86ae9da).

## [0.2.7](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.2.6...v0.2.7)

### Changed
- New documentation templates for environment status data sources [f611072](https://github.com/Altinity/terraform-provider-altinitycloud/commit/f611072).


## [0.2.6](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.2.5...v0.2.6)

### Added
- Remove resource environments from planning state when get not found [5a1d473](https://github.com/Altinity/terraform-provider-altinitycloud/commit/5a1d473).
- Add missing docs for `skip_deprovision_on_destroy` environment resource property [9915a01](https://github.com/Altinity/terraform-provider-altinitycloud/commit/9915a01).
- New examples and better descriptions for `altinitycloud_env_***_status` data sources [ff1d62a](https://github.com/Altinity/terraform-provider-altinitycloud/commit/ff1d62a)

### Changed
- Bump github.com/hashicorp/terraform-plugin-framework-validators to `0.13.0` [#66](https://github.com/Altinity/terraform-provider-altinitycloud/pull/66).
- Bump github.com/Yamashou/gqlgenc to `0.23.2` [#62](https://github.com/Altinity/terraform-provider-altinitycloud/pull/62).
- Bump github.com/hashicorp/terraform-plugin-framework to `1.10.0` [#64](https://github.com/Altinity/terraform-provider-altinitycloud/pull/64).
- Bump github.com/hashicorp/terraform-plugin-testing to `1.9.0` [#65](https://github.com/Altinity/terraform-provider-altinitycloud/pull/65).

### Fixed
- Increase minimun `zones` value to `2` for `altinitycloud_env_aws` [dd77f53](https://github.com/Altinity/terraform-provider-altinitycloud/commit/dd77f53)
- Fix `force_destroy` description on environment resources docs [19a695d](https://github.com/Altinity/terraform-provider-altinitycloud/commit/19a695d).
- Add reference to Altinity docs in environment resources docs [55d69b5](https://github.com/Altinity/terraform-provider-altinitycloud/commit/55d69b5)


## [0.2.5](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.2.4...v0.2.5)

### Changed
- Increase delete timeout to 60 minutes when deleting environments[ac426d7](https://github.com/Altinity/terraform-provider-altinitycloud/commit/ac426d7)
- Bump github.com/hashicorp/terraform-plugin-docs to `0.19.4` [#56](https://github.com/Altinity/terraform-provider-altinitycloud/pull/56).

### Fixed
- Make `cloud_connect` read-only for `altinitycloud_env_aws` data source[bfdd203](https://github.com/Altinity/terraform-provider-altinitycloud/commit/bfdd203)

## [0.2.4](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.2.3...v0.2.4)

### Changed
- Bump github.com/hashicorp/terraform-plugin-docs to `0.19.3` [#54](https://github.com/Altinity/terraform-provider-altinitycloud/pull/54).
- Bump github.com/hashicorp/terraform-plugin-framework to `1.9.0` [#55](https://github.com/Altinity/terraform-provider-altinitycloud/pull/55).
- Bump github.com/hashicorp/terraform-plugin-testing to `1.8.0` [#53](https://github.com/Altinity/terraform-provider-altinitycloud/pull/53).

### Fixed
- Documentation error when setting up peering connections for AWS environments [3851c8d](https://github.com/Altinity/terraform-provider-altinitycloud/commit/3851c8d).

## [0.2.3](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.2.2...v0.2.3)

### Changed
- Bump go to `1.21` [82082e8](https://github.com/Altinity/terraform-provider-altinitycloud/commit/82082e8).
- Bump github.com/hashicorp/terraform-plugin-go to `0.23.0` [#47](https://github.com/Altinity/terraform-provider-altinitycloud/pull/47).

## [0.2.2](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.2.1...v0.2.2)

### Added
- Add `pendingMFA` property to environment SDK schemas [fd67661](https://github.com/Altinity/terraform-provider-altinitycloud/commit/fd67661).

### Changed
- Bump github.com/Yamashou/gqlgenc to `0.23.1` [#28](https://github.com/Altinity/terraform-provider-altinitycloud/pull/28).
- Bump github.com/hashicorp/terraform-plugin-docs to `0.19.2` [#43](https://github.com/Altinity/terraform-provider-altinitycloud/pull/43).
- Bump github.com/hashicorp/terraform-plugin-framework to `1.8.0` [#36](https://github.com/Altinity/terraform-provider-altinitycloud/pull/36).

### Fixed
- Documentation typos on K8s environment [5f96183](https://github.com/Altinity/terraform-provider-altinitycloud/commit/5f96183).

## [0.2.1](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.2.0...v0.2.1)

### Fixed
- Update Azure docs and fix descriptions [#29](https://github.com/Altinity/terraform-provider-altinitycloud/pull/29).

## [0.2.0](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.1.2...v0.2.0)

### Added
- Azure Environment resource: `altinitycloud_env_azure` [#28](https://github.com/Altinity/terraform-provider-altinitycloud/pull/28).
- Azure Environment data source: `altinitycloud_env_azure` [#28](https://github.com/Altinity/terraform-provider-altinitycloud/pull/28).
- Azure Environment status data source: `altinitycloud_env_azure_status` [#28](https://github.com/Altinity/terraform-provider-altinitycloud/pull/28).

### Changed
- Bump github.com/hashicorp/terraform-plugin-go to `0.22.1` [#25](https://github.com/Altinity/terraform-provider-altinitycloud/pull/25).
- Bump github.com/hashicorp/terraform-plugin-framework to `1.7.0` [#27](https://github.com/Altinity/terraform-provider-altinitycloud/pull/27).
- Bump github.com/hashicorp/terraform-plugin-testing to `1.7.0` [#22](https://github.com/Altinity/terraform-provider-altinitycloud/pull/22).
- Bump github.com/Yamashou/gqlgenc to `0.19.3` [#24](https://github.com/Altinity/terraform-provider-altinitycloud/pull/24).
- Bump github.com/hashicorp/terraform-plugin-docs to `0.18.0` [#12](https://github.com/Altinity/terraform-provider-altinitycloud/pull/12).

### Fixed
- Remove `v` from prefix command [91fa91b](https://github.com/Altinity/terraform-provider-altinitycloud/commit/91fa91b3026edfdb6897765de60d2a1bdfac2780).
- Allow gen to work with default graphql file and url [c8afa98](https://github.com/Altinity/terraform-provider-altinitycloud/commit/c8afa98ebf566daa5ef4719a5927aaa18cc75392).
- Fix typo on k8s env sample [a339a62](https://github.com/Altinity/terraform-provider-altinitycloud/commit/a339a62b580b1d9a4e7fb83ae6527d2a6c299230).

## [0.1.2](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.1.1...v0.1.2)

### Added
- Allow env cluster deletion when destroyng `force_destroy_clusters` [259ed86](https://github.com/Altinity/terraform-provider-altinitycloud/commit/259ed86f1d18cd6d0ce6c93b4c0f65626bb90492).
- Added `bump` and `sync` commands to `Makefile` [ac3545f](https://github.com/Altinity/terraform-provider-altinitycloud/commit/ac3545f2fdb0e970b349dabb7e9afa2524680589).

### Changed
- Bump go to `1.20` [69f6a2e](https://github.com/Altinity/terraform-provider-altinitycloud/commit/69f6a2ea059df2bd2435c982b7ce2b2532d5e788).
- Bump github.com/hashicorp/terraform-plugin-go to `0.20.0` [d86d633](https://github.com/Altinity/terraform-provider-altinitycloud/commit/d86d6339523946655c6165a931ff43a64f1bca4b).

## [0.1.1](https://github.com/Altinity/terraform-provider-altinitycloud/compare/v0.1.0...v0.1.1)

### Fixed:
- Make load balancers `source_ip_ranges` property optional [1d9b688](https://github.com/Altinity/terraform-provider-altinitycloud/commit/1d9b688a704c36b2e5b8a19c97820db05ce24eb3).
- Fix load balancers `internal` mapper for k8s env [0cd00fd](https://github.com/Altinity/terraform-provider-altinitycloud/commit/0cd00fd51b462d970cd71323449c15b38c0336da).
- Fix load balancers `internal` mapper for aws and gcp envs [87f4303](https://github.com/Altinity/terraform-provider-altinitycloud/commit/0cd00fd51b462d970cd71323449c15b38c0336da).

### Changed:
- Bump github.com/hashicorp/terraform-plugin-testing to `1.6.0` [4d5a72f](https://github.com/Altinity/
terraform-provider-altinitycloud/commit/4d5a72f801091a45a39f7997ddb084f379901b54).
- Bump actions/setup-go to `5.0.0` [4982b08](https://github.com/Altinity/terraform-provider-altinitycloud/commit/4982b08f5b9fcb2ecae8c7e580c93f30842264bd).

## [0.1.0](https://github.com/Altinity/terraform-provider-altinitycloud/releases/tag/v0.1.0)

### Added

- Environment resources: `altinitycloud_env_aws`, `altinitycloud_env_gcp` and `altinitycloud_env_k8s`.
- Environment data sources: `altinitycloud_env_aws`, `altinitycloud_env_gcp` and `altinitycloud_env_k8s`.
- Environment status data sources: `altinitycloud_env_aws_status`, `altinitycloud_env_gcp_status` and `altinitycloud_env_k8s_status`.
- Environment certificates resource: `altinitycloud_env_certificate`.
