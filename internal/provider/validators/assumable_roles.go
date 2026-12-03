package validators

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

func UniqueAssumableRoleARNs() validator.Set {
	return UniqueObjectAttribute(
		"role_arn",
		"Duplicate Assumable Role",
		func(arn string) string {
			return fmt.Sprintf("assumable_roles contains more than one entry for role %q. Role ARNs must be unique.", arn)
		},
	)
}
