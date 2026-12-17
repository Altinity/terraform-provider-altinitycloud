package env

import (
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// What every env's cluster model must expose for the shared plan checks.
type ClickHouseClusterModel interface {
	ClickHouseKeeper() types.String
	ClickHouseShards() types.Int64
	ClickHouseExtraDiskNames() []string
	ClickHouseUsers() map[string]ClickHouseUserModel
	ClickHouseConnection() *ClickHouseConnectionModel
}

type ClickHouseUserModel struct {
	Profile                     types.String                 `tfsdk:"profile"`
	Quota                       types.String                 `tfsdk:"quota"`
	AccessManagement            types.Bool                   `tfsdk:"access_management"`
	NamedCollectionControl      types.Bool                   `tfsdk:"named_collection_control"`
	ShowNamedCollectionsSecrets types.Bool                   `tfsdk:"show_named_collections_secrets"`
	Databases                   types.List                   `tfsdk:"databases"`
	Grants                      types.List                   `tfsdk:"grants"`
	Password                    *ClickHouseUserPasswordModel `tfsdk:"password"`
}

type ClickHouseBackupModel struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

// Unknown until the API picks the default, and leaving it out keeps the current value.
func (b *ClickHouseBackupModel) KnownEnabled() *bool {
	if b == nil {
		return nil
	}
	return KnownBoolPointer(b.Enabled)
}

func ClickHouseBackupToModel(enabled bool) *ClickHouseBackupModel {
	return &ClickHouseBackupModel{Enabled: types.BoolValue(enabled)}
}

type ClickHouseConnectionModel struct {
	SourceIPRanges        types.Set  `tfsdk:"source_ip_ranges"`
	PublicEndpointEnabled types.Bool `tfsdk:"public_endpoint_enabled"`
	ZoneAwarenessEnabled  types.Bool `tfsdk:"zone_awareness_enabled"`
}

// A saved plan can otherwise undo a restriction added after the last refresh.
func (c *ClickHouseConnectionModel) ChangesFrom(prior *ClickHouseConnectionModel) *ClickHouseConnectionModel {
	if c == nil || prior == nil {
		return c
	}
	changes := ClickHouseConnectionModel{SourceIPRanges: types.SetNull(types.StringType)}
	if !c.SourceIPRanges.Equal(prior.SourceIPRanges) {
		changes.SourceIPRanges = c.SourceIPRanges
	}
	if !c.PublicEndpointEnabled.Equal(prior.PublicEndpointEnabled) {
		changes.PublicEndpointEnabled = c.PublicEndpointEnabled
	}
	if !c.ZoneAwarenessEnabled.Equal(prior.ZoneAwarenessEnabled) {
		changes.ZoneAwarenessEnabled = c.ZoneAwarenessEnabled
	}
	if changes.SourceIPRanges.IsNull() && changes.PublicEndpointEnabled.IsNull() && changes.ZoneAwarenessEnabled.IsNull() {
		return nil
	}
	return &changes
}

type ClickHouseConnectionFragment interface {
	GetSourceIPRanges() []string
	GetPublicEndpointEnabled() bool
	GetZoneAwarenessEnabled() bool
}

func ClickHouseConnectionToModel(c ClickHouseConnectionFragment) *ClickHouseConnectionModel {
	sourceIPRanges := slices.Clone(c.GetSourceIPRanges())
	slices.Sort(sourceIPRanges)
	ranges := make([]attr.Value, 0, len(sourceIPRanges))
	// The API stores duplicate ranges, which a set rejects.
	for _, r := range slices.Compact(sourceIPRanges) {
		ranges = append(ranges, types.StringValue(r))
	}
	return &ClickHouseConnectionModel{
		SourceIPRanges:        types.SetValueMust(types.StringType, ranges),
		PublicEndpointEnabled: types.BoolValue(c.GetPublicEndpointEnabled()),
		ZoneAwarenessEnabled:  types.BoolValue(c.GetZoneAwarenessEnabled()),
	}
}

// `enc_value` is write-only, like datadog's enc_api_key: the API never returns it.
type ClickHouseUserPasswordModel struct {
	Type     types.String `tfsdk:"type"`
	EncValue types.String `tfsdk:"enc_value"`
}

type ClickHouseProfileModel struct {
	Settings map[string]types.String `tfsdk:"settings"`
}

// The API's shape for one setting, shared so each env only converts its own generated types.
type ClickHouseSetting struct {
	Key   string
	Value string
}

// gqlgenc generates a distinct fragment type per env, so each env lowers its own into these.
type ClickHouseUserSpec struct {
	Name                        string
	Profile                     string
	Quota                       string
	AccessManagement            bool
	NamedCollectionControl      bool
	ShowNamedCollectionsSecrets bool
	Databases                   []string
	Grants                      []string
	PasswordType                string
}

type ClickHouseProfileSpec struct {
	Name     string
	Settings []ClickHouseSetting
}

type ClickHouseQuotaModel struct {
	KeyedBy        types.String                   `tfsdk:"keyed_by"`
	IPv4PrefixBits types.Int64                    `tfsdk:"ipv4_prefix_bits"`
	IPv6PrefixBits types.Int64                    `tfsdk:"ipv6_prefix_bits"`
	Intervals      []ClickHouseQuotaIntervalModel `tfsdk:"intervals"`
}

type ClickHouseQuotaIntervalModel struct {
	DurationSeconds                 types.Int64   `tfsdk:"duration"`
	Queries                         types.Int64   `tfsdk:"queries"`
	QuerySelects                    types.Int64   `tfsdk:"query_selects"`
	QueryInserts                    types.Int64   `tfsdk:"query_inserts"`
	Errors                          types.Int64   `tfsdk:"errors"`
	ResultRows                      types.Int64   `tfsdk:"result_rows"`
	ResultBytes                     types.Int64   `tfsdk:"result_bytes"`
	ReadRows                        types.Int64   `tfsdk:"read_rows"`
	ReadBytes                       types.Int64   `tfsdk:"read_bytes"`
	WrittenBytes                    types.Int64   `tfsdk:"written_bytes"`
	ExecutionTimeSeconds            types.Float64 `tfsdk:"execution_time"`
	FailedSequentialAuthentications types.Int64   `tfsdk:"failed_sequential_authentications"`
	QueriesPerNormalizedHash        types.Int64   `tfsdk:"queries_per_normalized_hash"`
}
