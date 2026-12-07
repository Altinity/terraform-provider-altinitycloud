package env

import (
	"context"
	"testing"

	clientsupport "github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestObjectsFromMap(t *testing.T) {
	ctx := context.Background()
	elemType := clientsupport.GetClickHouseQuotasAttribute().NestedObject.Type()

	t.Run("null and unknown maps read as nil", func(t *testing.T) {
		for _, m := range []types.Map{types.MapNull(elemType), types.MapUnknown(elemType)} {
			got, diags := ObjectsFromMap[ClickHouseQuotaModel](ctx, m)
			if diags.HasError() || got != nil {
				t.Errorf("expected nil without diags, got %#v / %v", got, diags)
			}
		}
	})

	t.Run("an unknown nested object reads leniently", func(t *testing.T) {
		objType, ok := elemType.(types.ObjectType)
		if !ok {
			t.Fatalf("expected an object element type, got %T", elemType)
		}
		attrs := map[string]attr.Value{}
		for name, at := range objType.AttrTypes {
			attrs[name] = unknownValue(t, ctx, at)
		}
		attrs["keyed_by"] = types.StringValue("IP_ADDRESS")
		obj := types.ObjectValueMust(objType.AttrTypes, attrs)
		m := types.MapValueMust(elemType, map[string]attr.Value{"q": obj})

		got, diags := ObjectsFromMap[ClickHouseQuotaModel](ctx, m)
		if diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		if got["q"].KeyedBy.ValueString() != "IP_ADDRESS" {
			t.Errorf("expected the quota keyed by name, got %#v", got)
		}
	})

	t.Run("an unknown entry keeps its name", func(t *testing.T) {
		objType, ok := elemType.(types.ObjectType)
		if !ok {
			t.Fatalf("expected an object element type, got %T", elemType)
		}
		m := types.MapValueMust(elemType, map[string]attr.Value{"q": types.ObjectUnknown(objType.AttrTypes)})

		got, diags := ObjectsFromMap[ClickHouseQuotaModel](ctx, m)
		if _, ok := got["q"]; diags.HasError() || !ok {
			t.Fatalf("expected q kept, got %#v / %v", got, diags)
		}
	})
}

func unknownValue(t *testing.T, ctx context.Context, at attr.Type) attr.Value {
	t.Helper()
	v, err := at.ValueFromTerraform(ctx, tftypes.NewValue(at.TerraformType(ctx), tftypes.UnknownValue))
	if err != nil {
		t.Fatalf("unknown %T: %v", at, err)
	}
	return v
}

func TestValidateClickHouseRemovals(t *testing.T) {
	if diags := ValidateClickHouseRemovals(types.BoolValue(false), []string{"ch"}, []string{"keeper"}); len(diags.Errors()) != 2 {
		t.Fatalf("expected one error per removed entry, got %v", diags)
	}
	if diags := ValidateClickHouseRemovals(types.BoolValue(true), []string{"ch"}, nil); diags.HasError() {
		t.Fatalf("force_destroy_clusters should allow removal, got %v", diags)
	}
	if diags := ValidateClickHouseRemovals(types.BoolUnknown(), []string{"ch"}, nil); diags.HasError() {
		t.Fatalf("an unknown flag is left to the apply-time check, got %v", diags)
	}
	if diags := ValidateClickHouseRemovals(types.BoolValue(false), nil, nil); diags.HasError() {
		t.Fatalf("nothing removed should pass, got %v", diags)
	}
}
