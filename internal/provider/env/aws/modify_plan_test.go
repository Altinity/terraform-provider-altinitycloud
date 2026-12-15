package env

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/testutil"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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
	env := func(t *testing.T, name string, allowDataLoss bool, clusters, keepers func(tftypes.Type) tftypes.Value) tftypes.Value {
		return buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{
			"name":                       func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, name) },
			"allow_clickhouse_data_loss": func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, allowDataLoss) },
			"clickhouse_clusters":        clusters,
			"clickhouse_keepers":         keepers,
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

	t.Run("allow_clickhouse_data_loss set in the same plan allows it", func(t *testing.T) {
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

func TestAWSModifyPlanClickHouseDataLoss(t *testing.T) {
	cfg := awsSchema(t)
	var applying atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !applying.Load() {
			t.Error("expected no env read when no names change")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"awsEnv":{"name":"env","specRevision":200,"spec":{"clickHouseClusters":[{"name":"ch"}]}}}}`)
	}))
	t.Cleanup(srv.Close)
	res := newAWSResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	cluster := func(t *testing.T, shards any, disks any) func(tftypes.Type) tftypes.Value {
		return func(at tftypes.Type) tftypes.Value {
			mapType, ok := at.(tftypes.Map)
			if !ok {
				t.Fatalf("expected a map type, got %T", at)
			}
			objType, ok := mapType.ElementType.(tftypes.Object)
			if !ok {
				t.Fatalf("expected an object element type, got %T", mapType.ElementType)
			}
			vals := map[string]tftypes.Value{}
			if err := buildObject(objType).As(&vals); err != nil {
				t.Fatal(err)
			}
			vals["shards"] = tftypes.NewValue(tftypes.Number, shards)

			disksType, ok := objType.AttributeTypes["extra_disks"].(tftypes.Map)
			if !ok {
				t.Fatalf("expected extra_disks to be a map, got %T", objType.AttributeTypes["extra_disks"])
			}
			diskType, ok := disksType.ElementType.(tftypes.Object)
			if !ok {
				t.Fatalf("expected an object disk type, got %T", disksType.ElementType)
			}
			if names, ok := disks.([]string); ok {
				elems := map[string]tftypes.Value{}
				for _, n := range names {
					elems[n] = buildObject(diskType)
				}
				disks = elems
			}
			vals["extra_disks"] = tftypes.NewValue(disksType, disks)
			return tftypes.NewValue(mapType, map[string]tftypes.Value{"ch": tftypes.NewValue(objType, vals)})
		}
	}
	env := func(t *testing.T, allowDataLoss bool, clusters func(tftypes.Type) tftypes.Value) tftypes.Value {
		return buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{
			"name":                       func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, "env") },
			"allow_clickhouse_data_loss": func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, allowDataLoss) },
			"clickhouse_clusters":        clusters,
		})
	}
	run := func(state, plan tftypes.Value) *resource.ModifyPlanResponse {
		resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: plan, Schema: cfg.Schema}}
		res.ModifyPlan(context.Background(), resource.ModifyPlanRequest{
			Config: tfsdk.Config{Raw: plan, Schema: cfg.Schema},
			State:  tfsdk.State{Raw: state, Schema: cfg.Schema},
			Plan:   tfsdk.Plan{Raw: plan, Schema: cfg.Schema},
		}, resp)
		return resp
	}
	errorPaths := func(resp *resource.ModifyPlanResponse) []string {
		var got []string
		for _, d := range resp.Diagnostics.Errors() {
			if withPath, ok := d.(diag.DiagnosticWithPath); ok {
				got = append(got, withPath.Path().String())
			}
		}
		return got
	}
	state := env(t, false, cluster(t, 2, []string{"disk1", "disk2"}))

	for _, c := range []struct {
		name string
		plan tftypes.Value
		want []string
	}{
		{"lowering shards", env(t, false, cluster(t, 1, []string{"disk1", "disk2"})), []string{`clickhouse_clusters["ch"].shards`}},
		{"renaming an extra disk removes the old one", env(t, false, cluster(t, 2, []string{"disk2", "disk3"})), []string{`clickhouse_clusters["ch"].extra_disks`}},
		{"dropping extra_disks removes every disk", env(t, false, cluster(t, 2, nil)), []string{`clickhouse_clusters["ch"].extra_disks`, `clickhouse_clusters["ch"].extra_disks`}},
		{"raising shards and adding a disk lose nothing", env(t, false, cluster(t, 3, []string{"disk1", "disk2", "disk3"})), nil},
		{"unknown shards and extra_disks wait for the apply", env(t, false, cluster(t, tftypes.UnknownValue, tftypes.UnknownValue)), nil},
		{"an unknown cluster waits for the apply", env(t, false, func(at tftypes.Type) tftypes.Value {
			mapType, ok := at.(tftypes.Map)
			if !ok {
				t.Fatalf("expected a map type, got %T", at)
			}
			return tftypes.NewValue(mapType, map[string]tftypes.Value{"ch": tftypes.NewValue(mapType.ElementType, tftypes.UnknownValue)})
		}), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := errorPaths(run(state, c.plan)); !slices.Equal(got, c.want) {
				t.Errorf("expected errors at %v, got %v", c.want, got)
			}
		})
	}

	t.Run("renaming the env replaces it rather than lowering its shards", func(t *testing.T) {
		renamed := buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{
			"name":                func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, "renamed") },
			"clickhouse_clusters": cluster(t, 1, nil),
		})
		if resp := run(state, renamed); resp.Diagnostics.HasError() {
			t.Fatalf("errored: %v", resp.Diagnostics.Errors())
		}
	})

	stateAt := func(revision int64) tftypes.Value {
		return buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{
			"name":                       func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, "env") },
			"allow_clickhouse_data_loss": func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, false) },
			"clickhouse_clusters":        cluster(t, 2, []string{"disk1", "disk2"}),
			"spec_revision":              func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, revision) },
		})
	}
	update := func(t *testing.T, state, plan tftypes.Value) diag.Diagnostics {
		applying.Store(true)
		t.Cleanup(func() { applying.Store(false) })
		resp := resource.UpdateResponse{State: tfsdk.State{Schema: cfg.Schema, Raw: state}}
		newPrivateState(&resp.Private)
		res.Update(context.Background(), resource.UpdateRequest{
			Config:  tfsdk.Config{Schema: cfg.Schema, Raw: plan},
			Plan:    tfsdk.Plan{Schema: cfg.Schema, Raw: plan},
			State:   tfsdk.State{Schema: cfg.Schema, Raw: state},
			Private: resp.Private,
		}, &resp)
		return resp.Diagnostics
	}

	t.Run("the apply refuses a loss the plan could not see", func(t *testing.T) {
		diags := update(t, stateAt(200), env(t, false, cluster(t, 1, []string{"disk1", "disk2"})))
		if len(diags.Errors()) != 1 || diags.Errors()[0].Summary() != "ClickHouse Data Loss Not Allowed" {
			t.Fatalf("expected the lowered shards refused, got %v", diags)
		}
	})

	t.Run("the apply refuses a plan made before the env changed", func(t *testing.T) {
		diags := update(t, stateAt(100), env(t, false, cluster(t, 3, []string{"disk1", "disk2"})))
		if len(diags.Errors()) != 1 || diags.Errors()[0].Summary() != "Environment Changed Since Plan" {
			t.Fatalf("expected the stale plan refused, got %v", diags)
		}
	})

	t.Run("an allowed loss still warns", func(t *testing.T) {
		resp := run(state, env(t, true, cluster(t, 1, []string{"disk2"})))
		if resp.Diagnostics.HasError() || len(resp.Diagnostics.Warnings()) != 2 {
			t.Fatalf("expected two warnings and no error, got %v", resp.Diagnostics)
		}
	})
}
