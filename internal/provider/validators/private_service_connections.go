package validators

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

func UniquePrivateServiceConnectionNames() validator.Set {
	return UniqueObjectAttribute(
		"name",
		"Duplicate Private Service Connection Name",
		func(name string) string {
			return fmt.Sprintf("private_service_connections contains more than one entry named %q. Connection names must be unique.", name)
		},
	)
}
