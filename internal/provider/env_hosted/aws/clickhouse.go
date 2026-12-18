package hosted_env

import (
	"context"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Name-keyed maps: Terraform pairs map entries with prior state by key, where list entries pair by index.
type AWSEnvHostedClickHouseClusterModel struct {
	Image          types.String                               `tfsdk:"image"`
	NodeType       types.String                               `tfsdk:"node_type"`
	ZoneIDs        types.List                                 `tfsdk:"zone_ids"`
	Shards         types.Int64                                `tfsdk:"shards"`
	Replicas       types.Int64                                `tfsdk:"replicas"`
	Stopped        types.Bool                                 `tfsdk:"stopped"`
	Keeper         types.String                               `tfsdk:"keeper"`
	Disk           *AWSEnvHostedClickHouseDiskModel           `tfsdk:"disk"`
	ExtraDisks     map[string]AWSEnvHostedClickHouseDiskModel `tfsdk:"extra_disks"`
	Users          map[string]common.ClickHouseUserModel      `tfsdk:"users"`
	Profiles       map[string]common.ClickHouseProfileModel   `tfsdk:"profiles"`
	Quotas         map[string]common.ClickHouseQuotaModel     `tfsdk:"quotas"`
	ServerSettings map[string]types.String                    `tfsdk:"server_settings"`
	Backup         *common.ClickHouseBackupModel              `tfsdk:"backup"`
	Connectivity   *common.ClickHouseConnectivityModel        `tfsdk:"connectivity"`
}

type AWSEnvHostedClickHouseKeeperModel struct {
	NodeType types.String                     `tfsdk:"node_type"`
	ZoneIDs  types.List                       `tfsdk:"zone_ids"`
	Replicas types.Int64                      `tfsdk:"replicas"`
	Stopped  types.Bool                       `tfsdk:"stopped"`
	Disk     *AWSEnvHostedClickHouseDiskModel `tfsdk:"disk"`
}

type AWSEnvHostedClickHouseDiskModel struct {
	SizeGiB        types.Int64 `tfsdk:"size_in_gib"`
	Iops           types.Int64 `tfsdk:"iops"`
	ThroughputMiBs types.Int64 `tfsdk:"throughput_in_mibps"`
}

func (c AWSEnvHostedClickHouseClusterModel) ClickHouseKeeper() types.String { return c.Keeper }
func (c AWSEnvHostedClickHouseClusterModel) ClickHouseShards() types.Int64  { return c.Shards }
func (c AWSEnvHostedClickHouseClusterModel) ClickHouseExtraDiskNames() []string {
	return common.SortedKeys(c.ExtraDisks)
}
func (c AWSEnvHostedClickHouseClusterModel) ClickHouseUsers() map[string]common.ClickHouseUserModel {
	return c.Users
}
func (c AWSEnvHostedClickHouseClusterModel) ClickHouseConnectivity() *common.ClickHouseConnectivityModel {
	return c.Connectivity
}

func clickHouseClustersToModel(prior map[string]AWSEnvHostedClickHouseClusterModel, clusters []*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters) (map[string]AWSEnvHostedClickHouseClusterModel, diag.Diagnostics) {
	models := common.ClickHouseOwnedToModel(prior, clusters, (*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters).GetName, clickHouseClusterToModel)
	return models, validateClickHouseQuotaLimits(models, clusters)
}

func clickHouseKeepersToModel(prior map[string]AWSEnvHostedClickHouseKeeperModel, keepers []*sdk.AWSEnvHostedSpecFragment_ClickHouseKeepers) map[string]AWSEnvHostedClickHouseKeeperModel {
	return common.ClickHouseOwnedToModel(prior, keepers, (*sdk.AWSEnvHostedSpecFragment_ClickHouseKeepers).GetName, clickHouseKeeperToModel)
}

func clickHouseKeepersToDataSourceModel(keepers []*sdk.AWSEnvHostedSpecFragment_ClickHouseKeepers) map[string]AWSEnvHostedClickHouseKeeperModel {
	return common.ClickHouseAllToModel(keepers, (*sdk.AWSEnvHostedSpecFragment_ClickHouseKeepers).GetName,
		func(prior AWSEnvHostedClickHouseKeeperModel, k *sdk.AWSEnvHostedSpecFragment_ClickHouseKeepers) AWSEnvHostedClickHouseKeeperModel {
			model := clickHouseKeeperToModel(prior, k)
			model.ZoneIDs = common.EmptyStringListIfNull(model.ZoneIDs)
			return model
		})
}

// A data source has no config whose null to echo, so its maps and lists are empty when there is nothing, sparing callers a null check.
func clickHouseClustersToDataSourceModel(clusters []*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters) (map[string]AWSEnvHostedClickHouseClusterModel, diag.Diagnostics) {
	models := common.ClickHouseAllToModel(clusters, (*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters).GetName,
		func(prior AWSEnvHostedClickHouseClusterModel, c *sdk.AWSEnvHostedSpecFragment_ClickHouseClusters) AWSEnvHostedClickHouseClusterModel {
			model := clickHouseClusterToModel(prior, c)
			model.ZoneIDs = common.EmptyStringListIfNull(model.ZoneIDs)
			model.Users = common.ClickHouseAllUsersToModel(clickHouseUserSpecs(c.Users))
			model.ExtraDisks = common.EmptyIfNil(model.ExtraDisks)
			model.Profiles = common.ClickHouseProfilesForDataSource(model.Profiles)
			model.Quotas = common.EmptyIfNil(model.Quotas)
			model.ServerSettings = common.EmptyIfNil(model.ServerSettings)
			return model
		})
	return models, validateClickHouseQuotaLimits(models, clusters)
}

// Only clusters kept in the model are checked, so one Terraform does not manage cannot fail the read.
func validateClickHouseQuotaLimits(models map[string]AWSEnvHostedClickHouseClusterModel, clusters []*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, c := range clusters {
		if _, kept := models[c.GetName()]; c != nil && kept {
			diags.Append(common.ValidateClickHouseQuotaLimits(c.Name, c.Quotas)...)
		}
	}
	return diags
}

func clickHouseDiskToModel(sizeGiB, iops, throughputMiBs int64) AWSEnvHostedClickHouseDiskModel {
	return AWSEnvHostedClickHouseDiskModel{
		SizeGiB:        types.Int64Value(sizeGiB),
		Iops:           common.Int64OrNull(iops),
		ThroughputMiBs: common.Int64OrNull(throughputMiBs),
	}
}

func clickHouseClusterToModel(prior AWSEnvHostedClickHouseClusterModel, c *sdk.AWSEnvHostedSpecFragment_ClickHouseClusters) AWSEnvHostedClickHouseClusterModel {
	var serverSettings []common.ClickHouseSetting
	for _, s := range c.ServerSettings {
		if s != nil {
			serverSettings = append(serverSettings, common.ClickHouseSetting{Key: s.Key, Value: s.Value})
		}
	}

	var profiles []common.ClickHouseProfileSpec
	for _, p := range c.Profiles {
		var settings []common.ClickHouseSetting
		for _, s := range p.Settings {
			settings = append(settings, common.ClickHouseSetting{Key: s.Key, Value: s.Value})
		}
		profiles = append(profiles, common.ClickHouseProfileSpec{Name: p.Name, Settings: settings})
	}

	extraDisks := common.EmptyMapLike(prior.ExtraDisks)
	if len(c.ExtraDisks) > 0 {
		extraDisks = make(map[string]AWSEnvHostedClickHouseDiskModel, len(c.ExtraDisks))
		for _, d := range c.ExtraDisks {
			extraDisks[d.Name] = clickHouseDiskToModel(d.SizeInGiB, d.Iops, d.ThroughputInMiBps)
		}
	}

	disk := clickHouseDiskToModel(c.Disk.SizeInGiB, c.Disk.Iops, c.Disk.ThroughputInMiBps)
	return AWSEnvHostedClickHouseClusterModel{
		Image:          types.StringValue(c.Image),
		NodeType:       types.StringValue(c.InstanceType),
		ZoneIDs:        common.StringListToModel(prior.ZoneIDs, c.ZoneIDs),
		Shards:         types.Int64Value(c.Shards),
		Replicas:       types.Int64Value(c.Replicas),
		Stopped:        types.BoolValue(c.Stopped),
		Keeper:         common.StringOrNull(c.Keeper),
		Disk:           &disk,
		ExtraDisks:     extraDisks,
		Users:          common.ClickHouseUsersToModel(prior.Users, clickHouseUserSpecs(c.Users)),
		Profiles:       common.ClickHouseProfilesToModel(prior.Profiles, profiles),
		Quotas:         common.ClickHouseQuotasToModel(prior.Quotas, c.Quotas),
		ServerSettings: common.ClickHouseSettingsToModel(prior.ServerSettings, serverSettings),
		Backup:         common.ClickHouseBackupToModel(c.Backup.Enabled),
		Connectivity:   common.ClickHouseConnectivityToModel(c.GetConnectivity()),
	}
}

func clickHouseKeeperToModel(prior AWSEnvHostedClickHouseKeeperModel, k *sdk.AWSEnvHostedSpecFragment_ClickHouseKeepers) AWSEnvHostedClickHouseKeeperModel {
	disk := clickHouseDiskToModel(k.Disk.SizeInGiB, k.Disk.Iops, k.Disk.ThroughputInMiBps)
	return AWSEnvHostedClickHouseKeeperModel{
		NodeType: types.StringValue(k.InstanceType),
		ZoneIDs:  common.StringListToModel(prior.ZoneIDs, k.ZoneIDs),
		Replicas: types.Int64Value(k.Replicas),
		Stopped:  types.BoolValue(k.Stopped),
		Disk:     &disk,
	}
}

func clickHouseUserSpecs(users []*sdk.AWSEnvHostedSpecFragment_ClickHouseClusters_Users) []common.ClickHouseUserSpec {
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

func clickHouseClustersToSDK(ctx context.Context, clusters map[string]AWSEnvHostedClickHouseClusterModel) ([]*sdk.AWSEnvHostedClickHouseClusterSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var input []*sdk.AWSEnvHostedClickHouseClusterSpecInput

	for _, name := range common.SortedKeys(clusters) {
		c := clusters[name]
		zoneIDs, diags := common.StringListToSDK(ctx, c.ZoneIDs)
		allDiags.Append(diags...)

		users, diags := clickHouseUsersToSDK(ctx, c.Users)
		allDiags.Append(diags...)

		connectivity, diags := common.ClickHouseConnectivityToSDK(ctx, c.Connectivity)
		allDiags.Append(diags...)

		var disk *sdk.AWSEnvHostedClickHouseClusterDiskSpecInput
		if c.Disk != nil {
			disk = &sdk.AWSEnvHostedClickHouseClusterDiskSpecInput{
				SizeInGiB:         c.Disk.SizeGiB.ValueInt64(),
				Iops:              common.KnownInt64Pointer(c.Disk.Iops),
				ThroughputInMiBps: common.KnownInt64Pointer(c.Disk.ThroughputMiBs),
			}
		}

		var extraDisks []*sdk.AWSEnvHostedClickHouseNamedDiskSpecInput
		for _, diskName := range common.SortedKeys(c.ExtraDisks) {
			d := c.ExtraDisks[diskName]
			extraDisks = append(extraDisks, &sdk.AWSEnvHostedClickHouseNamedDiskSpecInput{
				Name:              diskName,
				SizeInGiB:         d.SizeGiB.ValueInt64(),
				Iops:              common.KnownInt64Pointer(d.Iops),
				ThroughputInMiBps: common.KnownInt64Pointer(d.ThroughputMiBs),
			})
		}

		var profiles []*sdk.AWSEnvHostedClickHouseProfileSpecInput
		for _, profileName := range common.SortedKeys(c.Profiles) {
			profiles = append(profiles, &sdk.AWSEnvHostedClickHouseProfileSpecInput{
				Name: profileName,
				Settings: common.ClickHouseSettingsToSDK(c.Profiles[profileName].Settings, func(key string, value *string) *sdk.AWSEnvHostedClickHouseProfileSettingSpecInput {
					return &sdk.AWSEnvHostedClickHouseProfileSettingSpecInput{Key: key, Value: value}
				}),
			})
		}

		serverSettings := common.ClickHouseSettingsToSDK(c.ServerSettings, func(key string, value *string) *sdk.AWSEnvHostedClickHouseServerSettingSpecInput {
			return &sdk.AWSEnvHostedClickHouseServerSettingSpecInput{Key: key, Value: value}
		})

		var backup *sdk.AWSEnvHostedClickHouseBackupSpecInput
		if enabled := c.Backup.KnownEnabled(); enabled != nil {
			backup = &sdk.AWSEnvHostedClickHouseBackupSpecInput{Enabled: *enabled}
		}

		input = append(input, &sdk.AWSEnvHostedClickHouseClusterSpecInput{
			Name:           name,
			Image:          common.KnownStringPointer(c.Image),
			InstanceType:   c.NodeType.ValueString(),
			ZoneIDs:        zoneIDs,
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
			Backup:         backup,
			Connectivity:   (*sdk.AWSEnvHostedClickHouseConnectivitySpecInput)(connectivity),
		})
	}

	return input, allDiags
}

func clickHouseKeepersToSDK(ctx context.Context, keepers map[string]AWSEnvHostedClickHouseKeeperModel) ([]*sdk.AWSEnvHostedClickHouseKeeperSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var input []*sdk.AWSEnvHostedClickHouseKeeperSpecInput

	for _, name := range common.SortedKeys(keepers) {
		k := keepers[name]
		zoneIDs, diags := common.StringListToSDK(ctx, k.ZoneIDs)
		allDiags.Append(diags...)

		var disk *sdk.AWSEnvHostedClickHouseKeeperDiskSpecInput
		if k.Disk != nil {
			disk = &sdk.AWSEnvHostedClickHouseKeeperDiskSpecInput{
				SizeInGiB:         k.Disk.SizeGiB.ValueInt64(),
				Iops:              common.KnownInt64Pointer(k.Disk.Iops),
				ThroughputInMiBps: common.KnownInt64Pointer(k.Disk.ThroughputMiBs),
			}
		}

		input = append(input, &sdk.AWSEnvHostedClickHouseKeeperSpecInput{
			Name:         name,
			InstanceType: k.NodeType.ValueString(),
			ZoneIDs:      zoneIDs,
			Replicas:     common.KnownInt64Pointer(k.Replicas),
			Stopped:      common.KnownBoolPointer(k.Stopped),
			Disk:         disk,
		})
	}

	return input, allDiags
}

func clickHouseUsersToSDK(ctx context.Context, users map[string]common.ClickHouseUserModel) ([]*sdk.AWSEnvHostedClickHouseUserSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var input []*sdk.AWSEnvHostedClickHouseUserSpecInput

	for _, name := range common.SortedKeys(users) {
		u := users[name]
		grants, diags := common.StringListToSDK(ctx, u.Grants)
		allDiags.Append(diags...)
		databaseNames, diags := common.StringListToSDK(ctx, u.Databases)
		allDiags.Append(diags...)

		var databases []*sdk.AWSEnvHostedClickHouseUserDatabaseSpecInput
		for _, name := range databaseNames {
			databases = append(databases, &sdk.AWSEnvHostedClickHouseUserDatabaseSpecInput{Name: name})
		}

		var password *sdk.AWSEnvHostedClickHouseUserPasswordSpecInput
		if u.Password != nil {
			password = &sdk.AWSEnvHostedClickHouseUserPasswordSpecInput{
				Type:     sdk.AWSEnvHostedClickHouseUserPasswordType(u.Password.Type.ValueString()),
				EncValue: common.KnownStringPointer(u.Password.EncValue),
			}
		}

		input = append(input, &sdk.AWSEnvHostedClickHouseUserSpecInput{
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

func (c AWSEnvHostedClickHouseClusterModel) ForUpdate(prior AWSEnvHostedClickHouseClusterModel) AWSEnvHostedClickHouseClusterModel {
	c.Users = common.ClickHouseUsersForUpdate(c.Users, prior.Users)
	c.Connectivity = c.Connectivity.ChangesFrom(prior.Connectivity)
	return c
}

// A nil patch leaves the API's entries untouched; one is sent only when Terraform owns a change.
func clickHouseClustersPatch(planned, prior []*sdk.AWSEnvHostedClickHouseClusterSpecInput, remove []string) *sdk.AWSEnvHostedClickHouseClustersPatchInput {
	replace := common.ClickHouseChanged(planned, prior, func(c *sdk.AWSEnvHostedClickHouseClusterSpecInput) string { return c.Name })
	if len(replace) == 0 && len(remove) == 0 {
		return nil
	}
	return &sdk.AWSEnvHostedClickHouseClustersPatchInput{Replace: replace, Delete: remove}
}

func clickHouseKeepersPatch(planned, prior []*sdk.AWSEnvHostedClickHouseKeeperSpecInput, remove []string) *sdk.AWSEnvHostedClickHouseKeepersPatchInput {
	replace := common.ClickHouseChanged(planned, prior, func(k *sdk.AWSEnvHostedClickHouseKeeperSpecInput) string { return k.Name })
	if len(replace) == 0 && len(remove) == 0 {
		return nil
	}
	return &sdk.AWSEnvHostedClickHouseKeepersPatchInput{Replace: replace, Delete: remove}
}
