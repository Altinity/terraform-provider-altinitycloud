package env

import (
	"context"
	"reflect"

	clientsupport "github.com/altinity/terraform-provider-altinitycloud/internal/provider/common"
	"github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type EnvDataSourceBase struct {
	Client *client.Client
}

func (d *EnvDataSourceBase) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	sdk, ok := clientsupport.SDKFromProviderData(req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}

	d.Client = sdk.Client
}

// Non-nil blocks make the shared mappers expose the disabled state instead of null.
func DataSourceBlocks() (*MetricsEndpointModel, *DatadogModel) {
	return &MetricsEndpointModel{}, &DatadogModel{}
}

var attrValueType = reflect.TypeOf((*attr.Value)(nil)).Elem()

// Data sources have no omitted config to stay consistent with, so empty collections surface as [] instead of null.
func EmptyNilSlices(model any) {
	emptyNilSlices(reflect.ValueOf(model))
}

func emptyNilSlices(v reflect.Value) {
	if v.Type().Implements(attrValueType) {
		return
	}

	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			emptyNilSlices(v.Elem())
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if f := v.Field(i); f.CanSet() {
				emptyNilSlices(f)
			}
		}
	case reflect.Slice:
		if v.IsNil() {
			v.Set(reflect.MakeSlice(v.Type(), 0, 0))
			return
		}
		for i := range v.Len() {
			emptyNilSlices(v.Index(i))
		}
	}
}
