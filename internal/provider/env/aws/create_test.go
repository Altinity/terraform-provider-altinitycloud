package env

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const createdEnv = `{"name":"env","specRevision":7,"spec":{"resourcePrefix":"p"}}`

type createAPI struct {
	lookups  []string // answers to successive env lookups
	mutation func(w http.ResponseWriter)
	calls    []string
}

func (a *createAPI) run(t *testing.T) resource.CreateResponse {
	t.Helper()
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(string(body), "mutation") {
			a.calls = append(a.calls, "create")
			a.mutation(w)
			return
		}
		a.calls = append(a.calls, "get")
		answer := "null"
		if len(a.lookups) > 0 {
			answer, a.lookups = a.lookups[0], a.lookups[1:]
		}
		fmt.Fprintf(w, `{"data":{"awsEnv":%s}}`, answer)
	}))
	t.Cleanup(srv.Close)
	r := newAWSResource(sdk.NewClient(srv.Client(), srv.URL, nil))

	cfg := awsSchema(t)
	plan := buildConfig(t, cfg, map[string]func(tftypes.Type) tftypes.Value{
		"name": func(at tftypes.Type) tftypes.Value { return tftypes.NewValue(at, "env") },
	})
	resp := resource.CreateResponse{State: tfsdk.State{Schema: cfg.Schema, Raw: tftypes.NewValue(cfg.Schema.Type().TerraformType(ctx), nil)}}
	r.Create(ctx, resource.CreateRequest{
		Config: tfsdk.Config{Schema: cfg.Schema, Raw: plan},
		Plan:   tfsdk.Plan{Schema: cfg.Schema, Raw: plan},
	}, &resp)
	return resp
}

func badGateway(w http.ResponseWriter) { w.WriteHeader(http.StatusBadGateway) }

func TestCreateRecoversFromALostAnswer(t *testing.T) {
	ctx := context.Background()
	specRevision := func(t *testing.T, s tfsdk.State) types.Int64 {
		t.Helper()
		var v types.Int64
		if diags := s.GetAttribute(ctx, path.Root("spec_revision"), &v); diags.HasError() {
			t.Fatalf("unexpected diags: %v", diags)
		}
		return v
	}

	t.Run("an existing env is refused before creating", func(t *testing.T) {
		api := &createAPI{lookups: []string{createdEnv}, mutation: badGateway}
		resp := api.run(t)
		if errs := resp.Diagnostics.Errors(); len(errs) != 1 || errs[0].Summary() != "Environment Already Exists" {
			t.Fatalf("expected the existing env to be refused, got %v", resp.Diagnostics)
		}
		if strings.Join(api.calls, ",") != "get" {
			t.Errorf("expected no create request, got %v", api.calls)
		}
	})

	t.Run("a create that went through despite the error is tracked", func(t *testing.T) {
		api := &createAPI{lookups: []string{"null", createdEnv}, mutation: badGateway}
		resp := api.run(t)
		if resp.Diagnostics.HasError() || resp.Diagnostics.WarningsCount() != 1 {
			t.Fatalf("expected one warning and no error, got %v", resp.Diagnostics)
		}
		if got := specRevision(t, resp.State); got.ValueInt64() != 7 {
			t.Errorf("expected the state built from the read-back env, got spec_revision %v", got)
		}
	})

	t.Run("a create that did not go through fails without state", func(t *testing.T) {
		api := &createAPI{mutation: badGateway}
		resp := api.run(t)
		if !resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
			t.Fatalf("expected an error and no state, got %v / %v", resp.Diagnostics, resp.State.Raw)
		}
		if strings.Join(api.calls, ",") != "get,create,get" {
			t.Errorf("expected a read-back after the failed create, got %v", api.calls)
		}
	})

	t.Run("a refused create is not read back", func(t *testing.T) {
		api := &createAPI{lookups: []string{"null", createdEnv}, mutation: func(w http.ResponseWriter) {
			fmt.Fprint(w, `{"errors":[{"message":"conflict","path":["createAWSEnv"]}],"data":null}`)
		}}
		resp := api.run(t)
		if !resp.Diagnostics.HasError() || !resp.State.Raw.IsNull() {
			t.Fatalf("expected an error and no state, got %v / %v", resp.Diagnostics, resp.State.Raw)
		}
		if strings.Join(api.calls, ",") != "get,create" {
			t.Errorf("an env that appeared despite a refusal is someone else's and must not be read back, got %v", api.calls)
		}
	})
}
