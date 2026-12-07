package env

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestAWSModifyPlanSpecRevision(t *testing.T) {
	testutil.AssertModifyPlanSpecRevision(t, &AWSEnvResource{})
}

func TestAWSModifyPlanClickHouse(t *testing.T) {
	cfg := awsSchema(t)
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"awsEnv":{"name":"env","spec":{"clickHouseClusters":[{"name":"ch"},{"name":"other"}],"clickHouseKeepers":[{"name":"keeper"}]}}}}`)
	}))
	t.Cleanup(srv.Close)
	res := newAWSResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	entries := func(t *testing.T, names ...string) func(tftypes.Type) tftypes.Value {
		return func(at tftypes.Type) tftypes.Value {
			mapType, ok := at.(tftypes.Map)
			if !ok {
				t.Fatalf("expected a map type, got %T", at)
			}
			objType, ok := mapType.ElementType.(tftypes.Object)
			if !ok {
				t.Fatalf("expected an object element type, got %T", mapType.ElementType)
			}
			elems := map[string]tftypes.Value{}
			for _, n := range names {
				elems[n] = buildObject(objType)
			}
			return tftypes.NewValue(mapType, elems)
		}
	}
	env := func(t *testing.T, name string, force bool, clusters, keepers func(tftypes.Type) tftypes.Value) tftypes.Value {
		return buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{
			"name":                   func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, name) },
			"force_destroy_clusters": func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, force) },
			"clickhouse_clusters":    clusters,
			"clickhouse_keepers":     keepers,
		})
	}
	run := func(state, plan tftypes.Value) *resource.ModifyPlanResponse {
		requests.Store(0)
		resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: plan, Schema: cfg.Schema}}
		res.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
			Config: tfsdk.Config{Raw: plan, Schema: cfg.Schema},
			State:  tfsdk.State{Raw: state, Schema: cfg.Schema},
			Plan:   tfsdk.Plan{Raw: plan, Schema: cfg.Schema},
		}, resp)
		return resp
	}
	state := env(t, "env", false, entries(t, "ch", "other"), entries(t, "keeper"))

	t.Run("removing a cluster or keeper without the flag fails", func(t *testing.T) {
		resp := run(state, env(t, "env", false, entries(t, "other"), entries(t)))
		if got := len(resp.Diagnostics.Errors()); got != 2 {
			t.Fatalf("expected 2 errors, got %v", resp.Diagnostics.Errors())
		}
	})

	t.Run("force_destroy_clusters set in the same plan allows it", func(t *testing.T) {
		if resp := run(state, env(t, "env", true, entries(t, "other"), entries(t))); resp.Diagnostics.HasError() {
			t.Fatalf("errored: %v", resp.Diagnostics.Errors())
		}
		if requests.Load() == 0 {
			t.Error("expected deleting a Keeper to check the env's other clusters")
		}
	})

	t.Run("keeping every entry passes without the flag", func(t *testing.T) {
		if resp := run(state, env(t, "env", false, entries(t, "ch", "other"), entries(t, "keeper"))); resp.Diagnostics.HasError() {
			t.Fatalf("errored: %v", resp.Diagnostics.Errors())
		}
		if got := requests.Load(); got != 0 {
			t.Errorf("expected no env read for an unchanged plan, got %d", got)
		}
	})

	usingKeeper := func(t *testing.T, name string) func(tftypes.Type) tftypes.Value {
		return func(at tftypes.Type) tftypes.Value {
			mapType, ok := at.(tftypes.Map)
			if !ok {
				t.Fatalf("expected a map type, got %T", at)
			}
			objType, ok := mapType.ElementType.(tftypes.Object)
			if !ok {
				t.Fatalf("expected an object element type, got %T", mapType.ElementType)
			}
			obj := buildObject(objType)
			vals := map[string]tftypes.Value{}
			if err := obj.As(&vals); err != nil {
				t.Fatal(err)
			}
			vals["keeper"] = tftypes.NewValue(tftypes.String, "keeper")
			return tftypes.NewValue(mapType, map[string]tftypes.Value{name: tftypes.NewValue(objType, vals)})
		}
	}
	unknown := func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, tftypes.UnknownValue) }
	unknownEntry := func(t *testing.T, name string) func(tftypes.Type) tftypes.Value {
		return func(at tftypes.Type) tftypes.Value {
			mapType, ok := at.(tftypes.Map)
			if !ok {
				t.Fatalf("expected a map type, got %T", at)
			}
			return tftypes.NewValue(mapType, map[string]tftypes.Value{name: tftypes.NewValue(mapType.ElementType, tftypes.UnknownValue)})
		}
	}
	keeperState := env(t, "env", false, usingKeeper(t, "ch"), entries(t, "keeper"))

	t.Run("an unknown keeper map does not delete the keeper a cluster uses", func(t *testing.T) {
		if resp := run(keeperState, env(t, "env", false, usingKeeper(t, "ch"), unknown)); resp.Diagnostics.HasError() {
			t.Fatalf("errored: %v", resp.Diagnostics.Errors())
		}
	})

	t.Run("an unknown keeper entry does not delete the keeper", func(t *testing.T) {
		if resp := run(keeperState, env(t, "env", false, usingKeeper(t, "ch"), unknownEntry(t, "keeper"))); resp.Diagnostics.HasError() {
			t.Fatalf("errored: %v", resp.Diagnostics.Errors())
		}
		if got := requests.Load(); got != 0 {
			t.Errorf("expected no env read for an unchanged reference, got %d", got)
		}
	})

	t.Run("a new env with an unknown keeper map does not report the keeper missing", func(t *testing.T) {
		newEnv := tftypes.NewValue(cfg.Schema.Type().TerraformType(context.Background()), nil)
		if resp := run(newEnv, env(t, "env", false, usingKeeper(t, "ch"), unknown)); resp.Diagnostics.HasError() {
			t.Fatalf("errored: %v", resp.Diagnostics.Errors())
		}
	})

	t.Run("a rename adding the first cluster does not look up the new name", func(t *testing.T) {
		none := func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, nil) }
		if resp := run(env(t, "env", false, none, none), env(t, "renamed", false, entries(t, "ch"), none)); resp.Diagnostics.HasError() {
			t.Fatalf("errored: %v", resp.Diagnostics.Errors())
		}
		if got := requests.Load(); got != 0 {
			t.Errorf("expected no env read for a new env, got %d", got)
		}
	})
}

func buildObject(objType tftypes.Object) tftypes.Value {
	vals := map[string]tftypes.Value{}
	for name, at := range objType.AttributeTypes {
		vals[name] = tftypes.NewValue(at, nil)
	}
	return tftypes.NewValue(objType, vals)
}
