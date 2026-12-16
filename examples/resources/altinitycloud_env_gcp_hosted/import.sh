# Import the environment only. Its ClickHouse clusters and Keepers stay unmanaged.
terraform import altinitycloud_env_gcp_hosted.this "replace-with-environment-name"

# Import the environment together with the ClickHouse clusters and Keepers Terraform should manage.
terraform import altinitycloud_env_gcp_hosted.this "replace-with-environment-name:clusters=analytics,events;keepers=keeper"
