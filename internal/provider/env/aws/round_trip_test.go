package env

import (
	"context"
	"testing"

	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
)

func TestAWSEnvModel_RoundTripsIcebergCatalog(t *testing.T) {
	str := func(s string) *string { return &s }
	spec := &sdk.AWSEnvSpecFragment{
		Iceberg: &sdk.AWSEnvSpecFragment_Iceberg{Catalogs: []*sdk.AWSEnvSpecFragment_Iceberg_Catalogs{{
			Type:                   sdk.IcebergCatalogTypeSpecS3,
			CustomS3Bucket:         str("bucket"),
			CustomS3BucketPath:     str("path"),
			CustomS3TableBucketArn: str("arn:aws:s3tables:us-east-1:123456789012:bucket/t"),
			AWSRegion:              str("us-east-1"),
			RoleArn:                str("arn:aws:iam::123456789012:role/byok"),
			AssumeRoleArnrw:        str("arn:aws:iam::123456789012:role/rw"),
			AssumeRoleArnro:        str("arn:aws:iam::123456789012:role/ro"),
		}}},
	}

	var model AWSEnvModel
	if diags := model.toModel(sdk.GetAWSEnv_AWSEnv{Spec: spec}); diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	_, update, diags := model.toSDK(context.Background())
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	c, got := spec.Iceberg.Catalogs[0], update.Spec.Iceberg.Catalogs[0]
	for name, pair := range map[string][2]*string{
		"customS3Bucket":         {c.CustomS3Bucket, got.CustomS3Bucket},
		"customS3BucketPath":     {c.CustomS3BucketPath, got.CustomS3BucketPath},
		"customS3TableBucketARN": {c.CustomS3TableBucketArn, got.CustomS3TableBucketArn},
		"awsRegion":              {c.AWSRegion, got.AWSRegion},
		"roleARN":                {c.RoleArn, got.RoleArn},
		"assumeRoleARNRW":        {c.AssumeRoleArnrw, got.AssumeRoleArnrw},
		"assumeRoleARNRO":        {c.AssumeRoleArnro, got.AssumeRoleArnro},
	} {
		if pair[1] == nil || *pair[1] != *pair[0] {
			t.Errorf("iceberg catalog %s = %v, want %q", name, pair[1], *pair[0])
		}
	}
}
