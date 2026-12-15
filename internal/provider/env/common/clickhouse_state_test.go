package env

import (
	"math"
	"testing"

	sdk "github.com/altinity/terraform-provider-altinitycloud/internal/sdk/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func testList(t *testing.T, values ...string) types.List {
	t.Helper()
	elements := make([]attr.Value, 0, len(values))
	for _, v := range values {
		elements = append(elements, types.StringValue(v))
	}
	list, diags := types.ListValue(types.StringType, elements)
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	return list
}

func listStrings(t *testing.T, list types.List) []string {
	t.Helper()
	var values []string
	for _, e := range list.Elements() {
		v, ok := e.(types.String)
		if !ok {
			t.Fatalf("expected a string element, got %T", e)
		}
		values = append(values, v.ValueString())
	}
	return values
}

// Stand-ins for an env's fragment and model: ownership is decided on the name alone.
type testEntry struct{ Name string }

type testEntryModel struct{ From string }

func testEntryName(e *testEntry) string { return e.Name }

func testEntryToModel(_ testEntryModel, e *testEntry) testEntryModel {
	return testEntryModel{From: e.Name}
}

func TestClickHouseOwnedToModel(t *testing.T) {
	t.Run("without prior state nothing is adopted", func(t *testing.T) {
		got := ClickHouseOwnedToModel(nil, []*testEntry{{Name: "ch"}}, testEntryName, testEntryToModel)
		if got != nil {
			t.Errorf("expected nil, got %#v", got)
		}
	})

	t.Run("an entry absent from prior state is left alone", func(t *testing.T) {
		prior := map[string]testEntryModel{"mine": {}}
		got := ClickHouseOwnedToModel(prior, []*testEntry{{Name: "mine"}, {Name: "made-in-the-console"}}, testEntryName, testEntryToModel)

		if m, ok := got["mine"]; len(got) != 1 || !ok || m.From != "mine" {
			t.Errorf("expected only the managed entry, got %#v", got)
		}
	})

	t.Run("a managed entry deleted elsewhere drops out of state", func(t *testing.T) {
		prior := map[string]testEntryModel{"mine": {}, "gone": {}}
		got := ClickHouseOwnedToModel(prior, []*testEntry{{Name: "mine"}}, testEntryName, testEntryToModel)

		if _, ok := got["gone"]; len(got) != 1 || ok {
			t.Errorf("expected only mine, got %#v", got)
		}
	})

	t.Run("an empty prior map stays empty rather than null", func(t *testing.T) {
		for name, prior := range map[string]map[string]testEntryModel{
			"configured as {}":                {},
			"every managed entry was deleted": {"gone": {}},
		} {
			got := ClickHouseOwnedToModel(prior, []*testEntry{{Name: "made-in-the-console"}}, testEntryName, testEntryToModel)
			if got == nil || len(got) != 0 {
				t.Errorf("%s: expected an empty, non-nil map, got %#v", name, got)
			}
		}
	})

	t.Run("the mapper is handed the entry's own prior model", func(t *testing.T) {
		prior := map[string]testEntryModel{"mine": {From: "state"}}
		got := ClickHouseOwnedToModel(prior, []*testEntry{nil, {Name: "mine"}}, testEntryName,
			func(p testEntryModel, _ *testEntry) testEntryModel { return p })

		if got["mine"].From != "state" {
			t.Errorf("expected the prior model passed through, got %#v", got)
		}
	})
}

func TestClickHouseAllToModel(t *testing.T) {
	got := ClickHouseAllToModel([]*testEntry{{Name: "mine"}, nil, {Name: "made-in-the-console"}}, testEntryName, testEntryToModel)
	if len(got) != 2 || got["made-in-the-console"].From != "made-in-the-console" {
		t.Errorf("expected every entry, got %#v", got)
	}

	if got := ClickHouseAllToModel[testEntryModel, testEntry](nil, testEntryName, testEntryToModel); got == nil || len(got) != 0 {
		t.Errorf("an env without entries must be an empty map, not null, got %#v", got)
	}
}

func TestClickHouseQuotasToModel(t *testing.T) {
	queries := uint64(1000)
	prior := map[string]ClickHouseQuotaModel{"q": {}}

	got := ClickHouseQuotasToModel(prior, []*sdk.ClickHouseQuotaSpecFragment{{
		Name:    "q",
		KeyedBy: "IP_ADDRESS",
		Intervals: []*sdk.ClickHouseQuotaSpecFragment_Intervals{{
			Duration: 3600,
			Queries:  &queries,
		}},
	}})

	q := got["q"]
	if q.KeyedBy.ValueString() != "IP_ADDRESS" {
		t.Errorf("keyed_by = %v, want IP_ADDRESS", q.KeyedBy)
	}
	if !q.IPv4PrefixBits.IsNull() || !q.IPv6PrefixBits.IsNull() {
		t.Errorf("omitted prefix bits must stay null, got %v / %v", q.IPv4PrefixBits, q.IPv6PrefixBits)
	}
	i := q.Intervals[0]
	if i.DurationSeconds.ValueInt64() != 3600 || i.Queries.ValueInt64() != 1000 {
		t.Errorf("unexpected interval: %#v", i)
	}
	if !i.ReadRows.IsNull() || !i.ExecutionTimeSeconds.IsNull() {
		t.Errorf("unset limits must stay null, got %v / %v", i.ReadRows, i.ExecutionTimeSeconds)
	}
}

func TestClickHouseEmptyAPIEchoesMirrorThePlan(t *testing.T) {
	// JSON [] unmarshals to a non-nil empty slice; it must read back as whatever the plan held.
	if got := ClickHouseQuotasToModel(nil, []*sdk.ClickHouseQuotaSpecFragment{}); got != nil {
		t.Errorf("omitted quotas must stay nil, got %#v", got)
	}
	if got := ClickHouseQuotasToModel(map[string]ClickHouseQuotaModel{}, []*sdk.ClickHouseQuotaSpecFragment{}); got == nil || len(got) != 0 {
		t.Errorf("empty quotas in the plan must read back empty, not null, got %#v", got)
	}

	if EmptyMapLike[string](nil) != nil {
		t.Error("a null plan must read back null")
	}
	if EmptyMapLike(map[string]string{"a": "b"}) == nil {
		t.Error("a non-null plan must read back empty, not null")
	}

	if got := ClickHouseSettingsToModel(nil, []ClickHouseSetting{}); got != nil {
		t.Errorf("omitted settings must stay nil, got %#v", got)
	}
	if got := ClickHouseSettingsToModel(map[string]types.String{"a": types.StringValue("1")}, nil); got == nil || len(got) != 0 {
		t.Errorf("settings the plan declared must read back empty, not null, got %#v", got)
	}

	if got := StringListToModel(types.ListNull(types.StringType), []string{}); !got.IsNull() {
		t.Errorf("a list null in the plan must come back null, got %#v", got)
	}
	if got := StringListToModel(testList(t), []string{}); got.IsNull() || len(got.Elements()) != 0 {
		t.Errorf("a list empty in the plan must come back empty, got %#v", got)
	}
}

func TestClickHouseQuotaIntervalsFollowConfigOrder(t *testing.T) {
	prior := map[string]ClickHouseQuotaModel{"q": {
		Intervals: []ClickHouseQuotaIntervalModel{
			{DurationSeconds: types.Int64Value(86400)},
			{DurationSeconds: types.Int64Value(3600)},
		},
	}}

	got := ClickHouseQuotasToModel(prior, []*sdk.ClickHouseQuotaSpecFragment{{
		Name: "q",
		Intervals: []*sdk.ClickHouseQuotaSpecFragment_Intervals{
			{Duration: 3600},
			{Duration: 86400},
		},
	}})

	intervals := got["q"].Intervals
	if intervals[0].DurationSeconds.ValueInt64() != 86400 || intervals[1].DurationSeconds.ValueInt64() != 3600 {
		t.Errorf("expected config order [86400 3600], got %#v", intervals)
	}
}

// Unset values come back as zero values; they must read as null so removing them from config plans a reset.
func TestClickHouseUnsetValuesReadAsNull(t *testing.T) {
	if !StringOrNull("").IsNull() || !Int64OrNull(0).IsNull() {
		t.Errorf("zero values must read as null, got %v %v", StringOrNull(""), Int64OrNull(0))
	}
	if StringOrNull("k").ValueString() != "k" || Int64OrNull(3000).ValueInt64() != 3000 {
		t.Errorf("set values must round-trip, got %v %v", StringOrNull("k"), Int64OrNull(3000))
	}
}

func TestStringListToModel(t *testing.T) {
	got := listStrings(t, StringListToModel(testList(t, "us-east-1b", "us-east-1a"), []string{"us-east-1a", "us-east-1b"}))
	if len(got) != 2 || got[0] != "us-east-1b" {
		t.Errorf("expected config order, got %v", got)
	}
	if got := StringListToModel(types.ListUnknown(types.StringType), []string{"us-east-1a"}); got.IsUnknown() || len(got.Elements()) != 1 {
		t.Errorf("an unknown plan value must resolve to what the API returned, got %v", got)
	}
}

func TestValidateClickHouseQuotaLimits(t *testing.T) {
	fits, overflows := uint64(math.MaxInt64), uint64(math.MaxInt64)+1
	quotas := func(v uint64) []*sdk.ClickHouseQuotaSpecFragment {
		return []*sdk.ClickHouseQuotaSpecFragment{{Name: "q", Intervals: []*sdk.ClickHouseQuotaSpecFragment_Intervals{{Duration: 3600, ReadRows: &v}}}}
	}

	if diags := ValidateClickHouseQuotaLimits("ch", quotas(fits)); diags.HasError() {
		t.Errorf("MaxInt64 fits in Int64, got %v", diags)
	}
	// Set in the console or through the API, a UInt64 above MaxInt64 would read back negative.
	if diags := ValidateClickHouseQuotaLimits("ch", quotas(overflows)); len(diags.Errors()) != 1 {
		t.Errorf("expected one out-of-range error, got %v", diags)
	}

	duration := quotas(fits)
	duration[0].Intervals[0].Duration = overflows
	if diags := ValidateClickHouseQuotaLimits("ch", duration); len(diags.Errors()) != 1 {
		t.Errorf("expected the duration to be checked too, got %v", diags)
	}
}
