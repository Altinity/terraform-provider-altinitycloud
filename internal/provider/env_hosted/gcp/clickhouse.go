package hosted_env

import (
	"context"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Name-keyed maps: Terraform pairs map entries with prior state by key, where list entries pair by index.
type GCPEnvHostedClickHouseClusterModel struct {
	Image          types.String                               `tfsdk:"image"`
	MachineType    types.String                               `tfsdk:"machine_type"`
	Zones          types.List                                 `tfsdk:"zones"`
	Shards         types.Int64                                `tfsdk:"shards"`
	Replicas       types.Int64                                `tfsdk:"replicas"`
	Stopped        types.Bool                                 `tfsdk:"stopped"`
	Keeper         types.String                               `tfsdk:"keeper"`
	Disk           *GCPEnvHostedClickHouseDiskModel           `tfsdk:"disk"`
	ExtraDisks     map[string]GCPEnvHostedClickHouseDiskModel `tfsdk:"extra_disks"`
	Users          map[string]GCPEnvHostedClickHouseUserModel `tfsdk:"users"`
	Profiles       map[string]common.ClickHouseProfileModel   `tfsdk:"profiles"`
	Quotas         map[string]common.ClickHouseQuotaModel     `tfsdk:"quotas"`
	ServerSettings []common.ClickHouseSettingModel            `tfsdk:"server_settings"`
}

// The shared user model minus `networks`, which this resource does not expose.
type GCPEnvHostedClickHouseUserModel struct {
	Profile                     types.String                        `tfsdk:"profile"`
	Quota                       types.String                        `tfsdk:"quota"`
	AccessManagement            types.Bool                          `tfsdk:"access_management"`
	NamedCollectionControl      types.Bool                          `tfsdk:"named_collection_control"`
	ShowNamedCollectionsSecrets types.Bool                          `tfsdk:"show_named_collections_secrets"`
	Databases                   types.List                          `tfsdk:"databases"`
	Grants                      types.List                          `tfsdk:"grants"`
	Password                    *common.ClickHouseUserPasswordModel `tfsdk:"password"`
}

type GCPEnvHostedClickHouseKeeperModel struct {
	MachineType types.String                     `tfsdk:"machine_type"`
	Zones       types.List                       `tfsdk:"zones"`
	Replicas    types.Int64                      `tfsdk:"replicas"`
	Stopped     types.Bool                       `tfsdk:"stopped"`
	Disk        *GCPEnvHostedClickHouseDiskModel `tfsdk:"disk"`
}

type GCPEnvHostedClickHouseDiskModel struct {
	SizeGiB types.Int64 `tfsdk:"size_in_gib"`
}

func (c GCPEnvHostedClickHouseClusterModel) ClickHouseKeeper() types.String { return c.Keeper }
func (c GCPEnvHostedClickHouseClusterModel) ClickHouseShards() types.Int64  { return c.Shards }
func (c GCPEnvHostedClickHouseClusterModel) ClickHouseExtraDiskNames() []string {
	return common.SortedKeys(c.ExtraDisks)
}
func (c GCPEnvHostedClickHouseClusterModel) ClickHouseUsers() map[string]common.ClickHouseUserModel {
	return clickHouseUsersToCommon(c.Users)
}

func clickHouseUsersToCommon(users map[string]GCPEnvHostedClickHouseUserModel) map[string]common.ClickHouseUserModel {
	if users == nil {
		return nil
	}
	models := make(map[string]common.ClickHouseUserModel, len(users))
	for name, u := range users {
		models[name] = common.ClickHouseUserModel{
			Profile:                     u.Profile,
			Quota:                       u.Quota,
			AccessManagement:            u.AccessManagement,
			NamedCollectionControl:      u.NamedCollectionControl,
			ShowNamedCollectionsSecrets: u.ShowNamedCollectionsSecrets,
			Databases:                   u.Databases,
			Grants:                      u.Grants,
			Password:                    u.Password,
		}
	}
	return models
}

func clickHouseUsersFromCommon(users map[string]common.ClickHouseUserModel) map[string]GCPEnvHostedClickHouseUserModel {
	if users == nil {
		return nil
	}
	models := make(map[string]GCPEnvHostedClickHouseUserModel, len(users))
	for name, u := range users {
		models[name] = GCPEnvHostedClickHouseUserModel{
			Profile:                     u.Profile,
			Quota:                       u.Quota,
			AccessManagement:            u.AccessManagement,
			NamedCollectionControl:      u.NamedCollectionControl,
			ShowNamedCollectionsSecrets: u.ShowNamedCollectionsSecrets,
			Databases:                   u.Databases,
			Grants:                      u.Grants,
			Password:                    u.Password,
		}
	}
	return models
}

func clickHouseClustersToModel(prior map[string]GCPEnvHostedClickHouseClusterModel, clusters []*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters) (map[string]GCPEnvHostedClickHouseClusterModel, diag.Diagnostics) {
	models := common.ClickHouseOwnedToModel(prior, clusters, (*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters).GetName, clickHouseClusterToModel)
	return models, validateClickHouseQuotaLimits(models, clusters)
}

func clickHouseKeepersToModel(prior map[string]GCPEnvHostedClickHouseKeeperModel, keepers []*sdk.GCPEnvHostedSpecFragment_ClickHouseKeepers) map[string]GCPEnvHostedClickHouseKeeperModel {
	return common.ClickHouseOwnedToModel(prior, keepers, (*sdk.GCPEnvHostedSpecFragment_ClickHouseKeepers).GetName, clickHouseKeeperToModel)
}

func clickHouseKeepersToDataSourceModel(keepers []*sdk.GCPEnvHostedSpecFragment_ClickHouseKeepers) map[string]GCPEnvHostedClickHouseKeeperModel {
	return common.ClickHouseAllToModel(keepers, (*sdk.GCPEnvHostedSpecFragment_ClickHouseKeepers).GetName,
		func(prior GCPEnvHostedClickHouseKeeperModel, k *sdk.GCPEnvHostedSpecFragment_ClickHouseKeepers) GCPEnvHostedClickHouseKeeperModel {
			model := clickHouseKeeperToModel(prior, k)
			model.Zones = common.EmptyStringListIfNull(model.Zones)
			return model
		})
}

// A data source has no config whose null to echo, so its maps and lists are empty when there is nothing, sparing callers a null check.
func clickHouseClustersToDataSourceModel(clusters []*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters) (map[string]GCPEnvHostedClickHouseClusterModel, diag.Diagnostics) {
	models := common.ClickHouseAllToModel(clusters, (*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters).GetName,
		func(prior GCPEnvHostedClickHouseClusterModel, c *sdk.GCPEnvHostedSpecFragment_ClickHouseClusters) GCPEnvHostedClickHouseClusterModel {
			model := clickHouseClusterToModel(prior, c)
			model.Zones = common.EmptyStringListIfNull(model.Zones)
			model.Users = clickHouseUsersFromCommon(common.ClickHouseAllUsersToModel(clickHouseUserSpecs(c.Users)))
			model.ExtraDisks = common.EmptyIfNil(model.ExtraDisks)
			model.Profiles = common.ClickHouseProfilesForDataSource(model.Profiles)
			model.Quotas = common.EmptyIfNil(model.Quotas)
			model.ServerSettings = common.EmptySliceIfNil(model.ServerSettings)
			return model
		})
	return models, validateClickHouseQuotaLimits(models, clusters)
}

// Only clusters kept in the model are checked, so one Terraform does not manage cannot fail the read.
func validateClickHouseQuotaLimits(models map[string]GCPEnvHostedClickHouseClusterModel, clusters []*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, c := range clusters {
		if _, kept := models[c.GetName()]; c != nil && kept {
			diags.Append(common.ValidateClickHouseQuotaLimits(c.Name, c.Quotas)...)
		}
	}
	return diags
}

func clickHouseClusterToModel(prior GCPEnvHostedClickHouseClusterModel, c *sdk.GCPEnvHostedSpecFragment_ClickHouseClusters) GCPEnvHostedClickHouseClusterModel {
	var serverSettings []common.ClickHouseSettingModel
	for _, s := range c.ServerSettings {
		if s != nil {
			serverSettings = append(serverSettings, common.ClickHouseSettingModel{Key: types.StringValue(s.Key), Value: types.StringValue(s.Value)})
		}
	}

	var profiles []common.ClickHouseProfileSpec
	for _, p := range c.Profiles {
		var settings []common.ClickHouseSettingModel
		for _, s := range p.Settings {
			settings = append(settings, common.ClickHouseSettingModel{Key: types.StringValue(s.Key), Value: types.StringValue(s.Value)})
		}
		profiles = append(profiles, common.ClickHouseProfileSpec{Name: p.Name, Settings: settings})
	}

	extraDisks := common.EmptyMapLike(prior.ExtraDisks)
	if len(c.ExtraDisks) > 0 {
		extraDisks = make(map[string]GCPEnvHostedClickHouseDiskModel, len(c.ExtraDisks))
		for _, d := range c.ExtraDisks {
			extraDisks[d.Name] = GCPEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(d.SizeInGiB)}
		}
	}

	return GCPEnvHostedClickHouseClusterModel{
		Image:          types.StringValue(c.Image),
		MachineType:    types.StringValue(c.MachineType),
		Zones:          common.StringListToModel(prior.Zones, c.Zones),
		Shards:         types.Int64Value(c.Shards),
		Replicas:       types.Int64Value(c.Replicas),
		Stopped:        types.BoolValue(c.Stopped),
		Keeper:         common.StringOrNull(c.Keeper),
		Disk:           &GCPEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(c.Disk.SizeInGiB)},
		ExtraDisks:     extraDisks,
		Users:          clickHouseUsersFromCommon(common.ClickHouseUsersToModel(clickHouseUsersToCommon(prior.Users), clickHouseUserSpecs(c.Users))),
		Profiles:       common.ClickHouseProfilesToModel(prior.Profiles, profiles),
		Quotas:         common.ClickHouseQuotasToModel(prior.Quotas, c.Quotas),
		ServerSettings: common.ClickHouseSettingsToModel(prior.ServerSettings, serverSettings),
	}
}

func clickHouseKeeperToModel(prior GCPEnvHostedClickHouseKeeperModel, k *sdk.GCPEnvHostedSpecFragment_ClickHouseKeepers) GCPEnvHostedClickHouseKeeperModel {
	return GCPEnvHostedClickHouseKeeperModel{
		MachineType: types.StringValue(k.MachineType),
		Zones:       common.StringListToModel(prior.Zones, k.Zones),
		Replicas:    types.Int64Value(k.Replicas),
		Stopped:     types.BoolValue(k.Stopped),
		Disk:        &GCPEnvHostedClickHouseDiskModel{SizeGiB: types.Int64Value(k.Disk.SizeInGiB)},
	}
}

func clickHouseUserSpecs(users []*sdk.GCPEnvHostedSpecFragment_ClickHouseClusters_Users) []common.ClickHouseUserSpec {
	var specs []common.ClickHouseUserSpec
	for _, u := range users {
		if u == nil {
			continue
		}
		var databases []string
		for _, d := range u.Databases {
			if d != nil {
				databases = append(databases, d.Name)
			}
		}
		specs = append(specs, common.ClickHouseUserSpec{
			Name:                        u.Name,
			Profile:                     u.Profile,
			Quota:                       u.Quota,
			AccessManagement:            u.AccessManagement,
			NamedCollectionControl:      u.NamedCollectionControl,
			ShowNamedCollectionsSecrets: u.ShowNamedCollectionsSecrets,
			Databases:                   databases,
			Grants:                      u.Grants,
			PasswordType:                string(u.Password.Type),
		})
	}
	return specs
}

func clickHouseClustersToSDK(ctx context.Context, clusters map[string]GCPEnvHostedClickHouseClusterModel) ([]*sdk.GCPEnvHostedClickHouseClusterSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var input []*sdk.GCPEnvHostedClickHouseClusterSpecInput

	for _, name := range common.SortedKeys(clusters) {
		c := clusters[name]
		zones, diags := common.StringListToSDK(ctx, c.Zones)
		allDiags.Append(diags...)

		users, diags := clickHouseUsersToSDK(ctx, c.Users)
		allDiags.Append(diags...)

		var disk *sdk.GCPEnvHostedClickHouseClusterDiskSpecInput
		if c.Disk != nil {
			disk = &sdk.GCPEnvHostedClickHouseClusterDiskSpecInput{SizeInGiB: c.Disk.SizeGiB.ValueInt64()}
		}

		var extraDisks []*sdk.GCPEnvHostedClickHouseNamedDiskSpecInput
		for _, diskName := range common.SortedKeys(c.ExtraDisks) {
			extraDisks = append(extraDisks, &sdk.GCPEnvHostedClickHouseNamedDiskSpecInput{
				Name:      diskName,
				SizeInGiB: c.ExtraDisks[diskName].SizeGiB.ValueInt64(),
			})
		}

		var profiles []*sdk.GCPEnvHostedClickHouseProfileSpecInput
		for _, profileName := range common.SortedKeys(c.Profiles) {
			var settings []*sdk.GCPEnvHostedClickHouseProfileSettingSpecInput
			for _, s := range c.Profiles[profileName].Settings {
				settings = append(settings, &sdk.GCPEnvHostedClickHouseProfileSettingSpecInput{
					Key:   s.Key.ValueString(),
					Value: common.KnownStringPointer(s.Value),
				})
			}
			profiles = append(profiles, &sdk.GCPEnvHostedClickHouseProfileSpecInput{
				Name:     profileName,
				Settings: settings,
			})
		}

		var serverSettings []*sdk.GCPEnvHostedClickHouseServerSettingSpecInput
		for _, s := range c.ServerSettings {
			serverSettings = append(serverSettings, &sdk.GCPEnvHostedClickHouseServerSettingSpecInput{
				Key:   s.Key.ValueString(),
				Value: common.KnownStringPointer(s.Value),
			})
		}

		input = append(input, &sdk.GCPEnvHostedClickHouseClusterSpecInput{
			Name:           name,
			Image:          common.KnownStringPointer(c.Image),
			MachineType:    c.MachineType.ValueString(),
			Zones:          zones,
			Shards:         common.KnownInt64Pointer(c.Shards),
			Replicas:       common.KnownInt64Pointer(c.Replicas),
			Stopped:        common.KnownBoolPointer(c.Stopped),
			Keeper:         common.KnownStringPointer(c.Keeper),
			Disk:           disk,
			ExtraDisks:     extraDisks,
			Users:          users,
			Profiles:       profiles,
			Quotas:         common.ClickHouseQuotasToSDK(c.Quotas),
			ServerSettings: serverSettings,
		})
	}

	return input, allDiags
}

func clickHouseKeepersToSDK(ctx context.Context, keepers map[string]GCPEnvHostedClickHouseKeeperModel) ([]*sdk.GCPEnvHostedClickHouseKeeperSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var input []*sdk.GCPEnvHostedClickHouseKeeperSpecInput

	for _, name := range common.SortedKeys(keepers) {
		k := keepers[name]
		zones, diags := common.StringListToSDK(ctx, k.Zones)
		allDiags.Append(diags...)

		var disk *sdk.GCPEnvHostedClickHouseKeeperDiskSpecInput
		if k.Disk != nil {
			disk = &sdk.GCPEnvHostedClickHouseKeeperDiskSpecInput{SizeInGiB: k.Disk.SizeGiB.ValueInt64()}
		}

		input = append(input, &sdk.GCPEnvHostedClickHouseKeeperSpecInput{
			Name:        name,
			MachineType: k.MachineType.ValueString(),
			Zones:       zones,
			Replicas:    common.KnownInt64Pointer(k.Replicas),
			Stopped:     common.KnownBoolPointer(k.Stopped),
			Disk:        disk,
		})
	}

	return input, allDiags
}

func clickHouseUsersToSDK(ctx context.Context, users map[string]GCPEnvHostedClickHouseUserModel) ([]*sdk.GCPEnvHostedClickHouseUserSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var input []*sdk.GCPEnvHostedClickHouseUserSpecInput

	for _, name := range common.SortedKeys(users) {
		u := users[name]
		grants, diags := common.StringListToSDK(ctx, u.Grants)
		allDiags.Append(diags...)
		databaseNames, diags := common.StringListToSDK(ctx, u.Databases)
		allDiags.Append(diags...)

		var databases []*sdk.GCPEnvHostedClickHouseUserDatabaseSpecInput
		for _, name := range databaseNames {
			databases = append(databases, &sdk.GCPEnvHostedClickHouseUserDatabaseSpecInput{Name: name})
		}

		var password *sdk.GCPEnvHostedClickHouseUserPasswordSpecInput
		if u.Password != nil {
			password = &sdk.GCPEnvHostedClickHouseUserPasswordSpecInput{
				Type:     sdk.GCPEnvHostedClickHouseUserPasswordType(u.Password.Type.ValueString()),
				EncValue: common.KnownStringPointer(u.Password.EncValue),
			}
		}

		input = append(input, &sdk.GCPEnvHostedClickHouseUserSpecInput{
			Name:                        name,
			Profile:                     common.KnownStringPointer(u.Profile),
			Quota:                       common.KnownStringPointer(u.Quota),
			AccessManagement:            common.KnownBoolPointer(u.AccessManagement),
			NamedCollectionControl:      common.KnownBoolPointer(u.NamedCollectionControl),
			ShowNamedCollectionsSecrets: common.KnownBoolPointer(u.ShowNamedCollectionsSecrets),
			Databases:                   databases,
			Grants:                      grants,
			Password:                    password,
		})
	}

	return input, allDiags
}

func withoutUnchangedPasswords(clusters, prior map[string]GCPEnvHostedClickHouseClusterModel) map[string]GCPEnvHostedClickHouseClusterModel {
	return common.ClickHouseWithoutUnchangedPasswords(clusters, prior,
		func(c GCPEnvHostedClickHouseClusterModel, users map[string]common.ClickHouseUserModel) GCPEnvHostedClickHouseClusterModel {
			c.Users = clickHouseUsersFromCommon(users)
			return c
		})
}

// A nil patch leaves the API's entries untouched; one is sent only when Terraform owns a change.
func clickHouseClustersPatch(planned, prior []*sdk.GCPEnvHostedClickHouseClusterSpecInput, remove []string) *sdk.GCPEnvHostedClickHouseClustersPatchInput {
	replace := common.ClickHouseChanged(planned, prior, func(c *sdk.GCPEnvHostedClickHouseClusterSpecInput) string { return c.Name })
	if len(replace) == 0 && len(remove) == 0 {
		return nil
	}
	return &sdk.GCPEnvHostedClickHouseClustersPatchInput{Replace: replace, Delete: remove}
}

func clickHouseKeepersPatch(planned, prior []*sdk.GCPEnvHostedClickHouseKeeperSpecInput, remove []string) *sdk.GCPEnvHostedClickHouseKeepersPatchInput {
	replace := common.ClickHouseChanged(planned, prior, func(k *sdk.GCPEnvHostedClickHouseKeeperSpecInput) string { return k.Name })
	if len(replace) == 0 && len(remove) == 0 {
		return nil
	}
	return &sdk.GCPEnvHostedClickHouseKeepersPatchInput{Replace: replace, Delete: remove}
}
