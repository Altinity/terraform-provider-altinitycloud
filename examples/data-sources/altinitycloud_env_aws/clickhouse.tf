data "altinitycloud_env_aws" "current" {
  name = "acme-staging"
}

output "clickhouse_endpoints" {
  value = {
    for name, cluster in data.altinitycloud_env_aws.current.clickhouse_clusters :
    name => "https://${name}.${data.altinitycloud_env_aws.current.name}.altinity.cloud:8443"
  }
}
