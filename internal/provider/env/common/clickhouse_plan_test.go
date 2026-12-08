package env

import (
	"context"
	"strings"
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

func TestValidateClickHouseDataLoss(t *testing.T) {
	losses := ClickHouseRemovalDataLoss([]string{"ch"}, []string{"keeper"})

	diags := ValidateClickHouseDataLoss(types.BoolValue(false), losses)
	if len(diags.Errors()) != 2 {
		t.Fatalf("expected one error per loss, got %v", diags)
	}
	if detail := diags.Errors()[0].Detail(); !strings.Contains(detail, `"ch"`) || !strings.Contains(detail, "allow_clickhouse_data_loss = true") {
		t.Errorf("expected the error to name the cluster and the flag, got %q", detail)
	}

	diags = ValidateClickHouseDataLoss(types.BoolValue(true), losses)
	if diags.HasError() || len(diags.Warnings()) != 2 {
		t.Fatalf("an allowed loss should still warn, got %v", diags)
	}
	if diags := ValidateClickHouseDataLoss(types.BoolUnknown(), losses); len(diags) != 0 {
		t.Fatalf("an unknown flag is left to the apply-time check, got %v", diags)
	}
	if diags := ValidateClickHouseDataLoss(types.BoolValue(false), nil); len(diags) != 0 {
		t.Fatalf("no loss should pass, got %v", diags)
	}
}
