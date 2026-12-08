package env

import (
	"context"
	"maps"
	"slices"

	common "github.com/altinity/terraform-provider-altinitycloud/internal/provider/env/common"
	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func clickHouseClustersToModel(prior map[string]AWSEnvClickHouseClusterModel, clusters []*sdk.AWSEnvSpecFragment_ClickHouseClusters) (map[string]AWSEnvClickHouseClusterModel, diag.Diagnostics) {
	models := common.ClickHouseOwnedToModel(prior, clusters, (*sdk.AWSEnvSpecFragment_ClickHouseClusters).GetName, clickHouseClusterToModel)
	return models, validateClickHouseQuotaLimits(models, clusters)
}

func clickHouseKeepersToModel(prior map[string]AWSEnvClickHouseKeeperModel, keepers []*sdk.AWSEnvSpecFragment_ClickHouseKeepers) map[string]AWSEnvClickHouseKeeperModel {
	return common.ClickHouseOwnedToModel(prior, keepers, (*sdk.AWSEnvSpecFragment_ClickHouseKeepers).GetName, clickHouseKeeperToModel)
}

func clickHouseKeepersToDataSourceModel(keepers []*sdk.AWSEnvSpecFragment_ClickHouseKeepers) map[string]AWSEnvClickHouseKeeperModel {
	return common.ClickHouseAllToModel(keepers, (*sdk.AWSEnvSpecFragment_ClickHouseKeepers).GetName,
		func(prior AWSEnvClickHouseKeeperModel, k *sdk.AWSEnvSpecFragment_ClickHouseKeepers) AWSEnvClickHouseKeeperModel {
			model := clickHouseKeeperToModel(prior, k)
			model.Zones = common.EmptyStringListIfNull(model.Zones)
			return model
		})
}

// A data source has no config whose null to echo, so its maps and lists are empty when there is nothing, sparing callers a null check.
func clickHouseClustersToDataSourceModel(clusters []*sdk.AWSEnvSpecFragment_ClickHouseClusters) (map[string]AWSEnvClickHouseClusterModel, diag.Diagnostics) {
	models := common.ClickHouseAllToModel(clusters, (*sdk.AWSEnvSpecFragment_ClickHouseClusters).GetName,
		func(prior AWSEnvClickHouseClusterModel, c *sdk.AWSEnvSpecFragment_ClickHouseClusters) AWSEnvClickHouseClusterModel {
			model := clickHouseClusterToModel(prior, c)
			model.Zones = common.EmptyStringListIfNull(model.Zones)
			model.Users = clickHouseAllUsersToModel(c.Users)
			model.ExtraDisks = common.EmptyIfNil(model.ExtraDisks)
			model.Profiles = common.EmptyIfNil(model.Profiles)
			for name, p := range model.Profiles {
				p.Settings = common.EmptySliceIfNil(p.Settings)
				model.Profiles[name] = p
			}
			model.Quotas = common.EmptyIfNil(model.Quotas)
			model.ServerSettings = common.EmptySliceIfNil(model.ServerSettings)
			return model
		})
	return models, validateClickHouseQuotaLimits(models, clusters)
}

// Only clusters kept in the model are checked, so one Terraform does not manage cannot fail the read.
func validateClickHouseQuotaLimits(models map[string]AWSEnvClickHouseClusterModel, clusters []*sdk.AWSEnvSpecFragment_ClickHouseClusters) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, c := range clusters {
		if _, kept := models[c.GetName()]; c != nil && kept {
			diags.Append(common.ValidateClickHouseQuotaLimits(c.Name, c.Quotas)...)
		}
	}
	return diags
}

func clickHouseClusterToModel(prior AWSEnvClickHouseClusterModel, c *sdk.AWSEnvSpecFragment_ClickHouseClusters) AWSEnvClickHouseClusterModel {
	var serverSettings []AWSEnvClickHouseServerSettingModel
	for _, s := range c.ServerSettings {
		if s != nil {
			serverSettings = append(serverSettings, AWSEnvClickHouseServerSettingModel{Key: types.StringValue(s.Key), Value: types.StringValue(s.Value)})
		}
	}

	return AWSEnvClickHouseClusterModel{
		Image:        types.StringValue(c.Image),
		InstanceType: types.StringValue(c.InstanceType),
		Zones:        common.StringListToModel(prior.Zones, c.Zones),
		Shards:       types.Int64Value(c.Shards),
		Replicas:     types.Int64Value(c.Replicas),
		Stopped:      types.BoolValue(c.Stopped),
		Keeper:       common.StringOrNull(c.Keeper),
		Disk: &AWSEnvClickHouseClusterDiskModel{
			SizeGiB:        types.Int64Value(c.Disk.SizeInGiB),
			Iops:           common.Int64OrNull(c.Disk.Iops),
			ThroughputMiBs: common.Int64OrNull(c.Disk.ThroughputInMiBps),
		},
		ExtraDisks: clickHouseExtraDisksToModel(prior.ExtraDisks, c.ExtraDisks),
		Users:      clickHouseUsersToModel(prior.Users, c.Users),
		Profiles:   clickHouseProfilesToModel(prior.Profiles, c.Profiles),
		Quotas:     common.ClickHouseQuotasToModel(prior.Quotas, c.Quotas),
		ServerSettings: clickHouseSettingsToModel(prior.ServerSettings, serverSettings,
			func(m AWSEnvClickHouseServerSettingModel) string { return m.Key.ValueString() }),
	}
}

func clickHouseKeeperToModel(prior AWSEnvClickHouseKeeperModel, k *sdk.AWSEnvSpecFragment_ClickHouseKeepers) AWSEnvClickHouseKeeperModel {
	return AWSEnvClickHouseKeeperModel{
		InstanceType: types.StringValue(k.InstanceType),
		Zones:        common.StringListToModel(prior.Zones, k.Zones),
		Replicas:     types.Int64Value(k.Replicas),
		Stopped:      types.BoolValue(k.Stopped),
		Disk: &AWSEnvClickHouseKeeperDiskModel{
			SizeGiB:        types.Int64Value(k.Disk.SizeInGiB),
			Iops:           common.Int64OrNull(k.Disk.Iops),
			ThroughputMiBs: common.Int64OrNull(k.Disk.ThroughputInMiBps),
		},
	}
}

func clickHouseExtraDisksToModel(prior map[string]AWSEnvClickHouseNamedDiskModel, disks []*sdk.AWSEnvSpecFragment_ClickHouseClusters_ExtraDisks) map[string]AWSEnvClickHouseNamedDiskModel {
	if len(disks) == 0 {
		return common.EmptyMapLike(prior)
	}

	models := make(map[string]AWSEnvClickHouseNamedDiskModel, len(disks))
	for _, d := range disks {
		models[d.Name] = AWSEnvClickHouseNamedDiskModel{
			SizeGiB:        types.Int64Value(d.SizeInGiB),
			Iops:           common.Int64OrNull(d.Iops),
			ThroughputMiBs: common.Int64OrNull(d.ThroughputInMiBps),
		}
	}

	return models
}

// Platform-injected users can never be declared, so keeping them would diverge state from plan.
func clickHouseUsersToModel(prior map[string]AWSEnvClickHouseUserModel, users []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Users) map[string]AWSEnvClickHouseUserModel {
	models := make(map[string]AWSEnvClickHouseUserModel, len(users))
	for _, u := range users {
		if u == nil || slices.Contains(reservedClickHouseUsers, u.Name) {
			continue
		}
		models[u.Name] = clickHouseUserToModel(prior[u.Name], u)
	}

	if len(models) == 0 {
		return common.EmptyMapLike(prior)
	}
	return models
}

func clickHouseAllUsersToModel(users []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Users) map[string]AWSEnvClickHouseUserModel {
	models := make(map[string]AWSEnvClickHouseUserModel, len(users))
	for _, u := range users {
		if u == nil || slices.Contains(reservedClickHouseUsers, u.Name) {
			continue
		}
		model := clickHouseUserToModel(AWSEnvClickHouseUserModel{}, u)
		model.Databases = common.EmptyStringListIfNull(model.Databases)
		model.Grants = common.EmptyStringListIfNull(model.Grants)
		if model.Networks == nil {
			model.Networks = &AWSEnvClickHouseUserNetworksModel{Ips: types.ListNull(types.StringType)}
		}
		model.Networks.Ips = common.EmptyStringListIfNull(model.Networks.Ips)
		models[u.Name] = model
	}

	return models
}

func clickHouseUserToModel(prior AWSEnvClickHouseUserModel, u *sdk.AWSEnvSpecFragment_ClickHouseClusters_Users) AWSEnvClickHouseUserModel {
	var databases []string
	for _, d := range u.Databases {
		if d != nil {
			databases = append(databases, d.Name)
		}
	}

	// The API never returns enc_value, so it can only come from the config.
	encValue := types.StringNull()
	if prior.Password != nil {
		encValue = prior.Password.EncValue
	}

	// The API always returns networks, so an omitted block stays null unless it lists addresses.
	var networks *AWSEnvClickHouseUserNetworksModel
	if prior.Networks != nil || len(u.Networks.Ips) > 0 {
		priorIps := types.ListNull(types.StringType)
		if prior.Networks != nil {
			priorIps = prior.Networks.Ips
		}
		networks = &AWSEnvClickHouseUserNetworksModel{Ips: common.StringListToModel(priorIps, u.Networks.Ips)}
	}

	return AWSEnvClickHouseUserModel{
		Profile:                     common.StringOrNull(u.Profile),
		Quota:                       common.StringOrNull(u.Quota),
		Networks:                    networks,
		AccessManagement:            types.BoolValue(u.AccessManagement),
		NamedCollectionControl:      types.BoolValue(u.NamedCollectionControl),
		ShowNamedCollectionsSecrets: types.BoolValue(u.ShowNamedCollectionsSecrets),
		Databases:                   common.StringListToModel(prior.Databases, databases),
		Grants:                      common.StringListToModel(prior.Grants, u.Grants),
		Password: &AWSEnvClickHouseUserPasswordModel{
			Type:     types.StringValue(string(u.Password.Type)),
			EncValue: encValue,
		},
	}
}

func clickHouseProfilesToModel(prior map[string]AWSEnvClickHouseProfileModel, profiles []*sdk.AWSEnvSpecFragment_ClickHouseClusters_Profiles) map[string]AWSEnvClickHouseProfileModel {
	if len(profiles) == 0 {
		return common.EmptyMapLike(prior)
	}

	models := make(map[string]AWSEnvClickHouseProfileModel, len(profiles))
	for _, p := range profiles {
		var settings []AWSEnvClickHouseProfileSettingModel
		for _, s := range p.Settings {
			settings = append(settings, AWSEnvClickHouseProfileSettingModel{Key: types.StringValue(s.Key), Value: types.StringValue(s.Value)})
		}

		models[p.Name] = AWSEnvClickHouseProfileModel{
			Settings: clickHouseSettingsToModel(prior[p.Name].Settings, settings,
				func(m AWSEnvClickHouseProfileSettingModel) string { return m.Key.ValueString() }),
		}
	}

	return models
}

// Profile and server settings are separate API types of the same shape.
func clickHouseSettingsToModel[M any](prior, settings []M, key func(M) string) []M {
	if len(settings) == 0 {
		return common.EmptySliceLike(prior)
	}
	return common.ReorderByKey(prior, settings, key, key)
}

func clickHouseClustersToSDK(ctx context.Context, clusters map[string]AWSEnvClickHouseClusterModel) ([]*sdk.AWSEnvClickHouseClusterSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var input []*sdk.AWSEnvClickHouseClusterSpecInput

	for _, name := range common.SortedKeys(clusters) {
		c := clusters[name]
		zones, diags := common.StringListToSDK(ctx, c.Zones)
		allDiags.Append(diags...)

		users, diags := clickHouseUsersToSDK(ctx, c.Users)
		allDiags.Append(diags...)

		var extraDisks []*sdk.AWSEnvClickHouseNamedDiskSpecInput
		for _, diskName := range common.SortedKeys(c.ExtraDisks) {
			d := c.ExtraDisks[diskName]
			extraDisks = append(extraDisks, &sdk.AWSEnvClickHouseNamedDiskSpecInput{
				Name:              diskName,
				SizeInGiB:         d.SizeGiB.ValueInt64(),
				Iops:              common.KnownInt64Pointer(d.Iops),
				ThroughputInMiBps: common.KnownInt64Pointer(d.ThroughputMiBs),
			})
		}

		var profiles []*sdk.AWSEnvClickHouseProfileSpecInput
		for _, profileName := range common.SortedKeys(c.Profiles) {
			p := c.Profiles[profileName]
			var settings []*sdk.AWSEnvClickHouseProfileSettingSpecInput
			for _, s := range p.Settings {
				settings = append(settings, &sdk.AWSEnvClickHouseProfileSettingSpecInput{
					Key:   s.Key.ValueString(),
					Value: common.KnownStringPointer(s.Value),
				})
			}
			profiles = append(profiles, &sdk.AWSEnvClickHouseProfileSpecInput{
				Name:     profileName,
				Settings: settings,
			})
		}

		var serverSettings []*sdk.AWSEnvClickHouseServerSettingSpecInput
		for _, s := range c.ServerSettings {
			serverSettings = append(serverSettings, &sdk.AWSEnvClickHouseServerSettingSpecInput{
				Key:   s.Key.ValueString(),
				Value: common.KnownStringPointer(s.Value),
			})
		}

		input = append(input, &sdk.AWSEnvClickHouseClusterSpecInput{
			Name:           name,
			Image:          common.KnownStringPointer(c.Image),
			InstanceType:   c.InstanceType.ValueString(),
			Zones:          zones,
			Shards:         common.KnownInt64Pointer(c.Shards),
			Replicas:       common.KnownInt64Pointer(c.Replicas),
			Stopped:        common.KnownBoolPointer(c.Stopped),
			Keeper:         common.KnownStringPointer(c.Keeper),
			Disk:           clickHouseDiskToSDK(c.Disk),
			ExtraDisks:     extraDisks,
			Users:          users,
			Profiles:       profiles,
			Quotas:         common.ClickHouseQuotasToSDK(c.Quotas),
			ServerSettings: serverSettings,
		})
	}

	return input, allDiags
}

func clickHouseKeepersToSDK(ctx context.Context, keepers map[string]AWSEnvClickHouseKeeperModel) ([]*sdk.AWSEnvClickHouseKeeperSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var input []*sdk.AWSEnvClickHouseKeeperSpecInput

	for _, name := range common.SortedKeys(keepers) {
		k := keepers[name]
		zones, diags := common.StringListToSDK(ctx, k.Zones)
		allDiags.Append(diags...)

		var disk *sdk.AWSEnvClickHouseKeeperDiskSpecInput
		if k.Disk != nil {
			disk = &sdk.AWSEnvClickHouseKeeperDiskSpecInput{
				SizeInGiB:         k.Disk.SizeGiB.ValueInt64(),
				Iops:              common.KnownInt64Pointer(k.Disk.Iops),
				ThroughputInMiBps: common.KnownInt64Pointer(k.Disk.ThroughputMiBs),
			}
		}

		input = append(input, &sdk.AWSEnvClickHouseKeeperSpecInput{
			Name:         name,
			InstanceType: k.InstanceType.ValueString(),
			Zones:        zones,
			Replicas:     common.KnownInt64Pointer(k.Replicas),
			Stopped:      common.KnownBoolPointer(k.Stopped),
			Disk:         disk,
		})
	}

	return input, allDiags
}

// The API applies every enc_value it is sent, so resending an unchanged one would undo a password changed outside Terraform.
func withoutUnchangedPasswords(clusters, prior map[string]AWSEnvClickHouseClusterModel) map[string]AWSEnvClickHouseClusterModel {
	stripped := maps.Clone(clusters)
	for clusterName, c := range clusters {
		priorUsers := prior[clusterName].Users
		users := maps.Clone(c.Users)
		for userName, u := range c.Users {
			p, ok := priorUsers[userName]
			if !ok || u.Password == nil || p.Password == nil ||
				!u.Password.Type.Equal(p.Password.Type) || !u.Password.EncValue.Equal(p.Password.EncValue) {
				continue
			}
			u.Password = &AWSEnvClickHouseUserPasswordModel{Type: u.Password.Type, EncValue: types.StringNull()}
			users[userName] = u
		}
		c.Users = users
		stripped[clusterName] = c
	}
	return stripped
}

// A nil patch leaves the API's entries untouched; one is sent only when Terraform owns a change.
func clickHouseClustersPatch(planned, prior []*sdk.AWSEnvClickHouseClusterSpecInput, remove []string) *sdk.AWSEnvClickHouseClustersPatchInput {
	replace := common.ClickHouseChanged(planned, prior, func(c *sdk.AWSEnvClickHouseClusterSpecInput) string { return c.Name })
	if len(replace) == 0 && len(remove) == 0 {
		return nil
	}
	return &sdk.AWSEnvClickHouseClustersPatchInput{Replace: replace, Delete: remove}
}

func clickHouseKeepersPatch(planned, prior []*sdk.AWSEnvClickHouseKeeperSpecInput, remove []string) *sdk.AWSEnvClickHouseKeepersPatchInput {
	replace := common.ClickHouseChanged(planned, prior, func(k *sdk.AWSEnvClickHouseKeeperSpecInput) string { return k.Name })
	if len(replace) == 0 && len(remove) == 0 {
		return nil
	}
	return &sdk.AWSEnvClickHouseKeepersPatchInput{Replace: replace, Delete: remove}
}

func clickHouseDiskToSDK(disk *AWSEnvClickHouseClusterDiskModel) *sdk.AWSEnvClickHouseClusterDiskSpecInput {
	if disk == nil {
		return nil
	}

	return &sdk.AWSEnvClickHouseClusterDiskSpecInput{
		SizeInGiB:         disk.SizeGiB.ValueInt64(),
		Iops:              common.KnownInt64Pointer(disk.Iops),
		ThroughputInMiBps: common.KnownInt64Pointer(disk.ThroughputMiBs),
	}
}

func clickHouseUsersToSDK(ctx context.Context, users map[string]AWSEnvClickHouseUserModel) ([]*sdk.AWSEnvClickHouseUserSpecInput, diag.Diagnostics) {
	var allDiags diag.Diagnostics
	var input []*sdk.AWSEnvClickHouseUserSpecInput

	for _, name := range common.SortedKeys(users) {
		u := users[name]
		grants, diags := common.StringListToSDK(ctx, u.Grants)
		allDiags.Append(diags...)
		databaseNames, diags := common.StringListToSDK(ctx, u.Databases)
		allDiags.Append(diags...)

		var databases []*sdk.AWSEnvClickHouseUserDatabaseSpecInput
		for _, name := range databaseNames {
			databases = append(databases, &sdk.AWSEnvClickHouseUserDatabaseSpecInput{Name: name})
		}

		var networks *sdk.AWSEnvClickHouseUserNetworksSpecInput
		if u.Networks != nil {
			ips, diags := common.StringListToSDK(ctx, u.Networks.Ips)
			allDiags.Append(diags...)
			networks = &sdk.AWSEnvClickHouseUserNetworksSpecInput{Ips: ips}
		}

		var password *sdk.AWSEnvClickHouseUserPasswordSpecInput
		if u.Password != nil {
			password = &sdk.AWSEnvClickHouseUserPasswordSpecInput{
				Type:     sdk.AWSEnvClickHouseUserPasswordType(u.Password.Type.ValueString()),
				EncValue: common.KnownStringPointer(u.Password.EncValue),
			}
		}

		input = append(input, &sdk.AWSEnvClickHouseUserSpecInput{
			Name:                        name,
			Profile:                     common.KnownStringPointer(u.Profile),
			Quota:                       common.KnownStringPointer(u.Quota),
			Networks:                    networks,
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
