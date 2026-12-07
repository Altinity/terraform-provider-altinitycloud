package env

import (
	"slices"
	"testing"
)

func TestParseClickHouseImportID(t *testing.T) {
	cases := []struct {
		id       string
		env      string
		clusters []string
		keepers  []string
		wantErr  bool
	}{
		{id: "prod", env: "prod"},
		{id: "prod:clusters=ch1", env: "prod", clusters: []string{"ch1"}},
		{id: "prod:keepers=k", env: "prod", keepers: []string{"k"}},
		{id: "prod:clusters=ch1,ch2;keepers=k", env: "prod", clusters: []string{"ch1", "ch2"}, keepers: []string{"k"}},
		{id: "prod:keepers=k;clusters=ch1", env: "prod", clusters: []string{"ch1"}, keepers: []string{"k"}},
		{id: "", wantErr: true},
		{id: ":clusters=ch1", wantErr: true},
		{id: "prod:", wantErr: true},
		{id: "prod:clusters", wantErr: true},
		{id: "prod:clusters=", wantErr: true},
		{id: "prod:clusters=ch1,", wantErr: true},
		{id: "prod:clusters=ch1,ch1", wantErr: true},
		{id: "prod:clusters=ch1;clusters=ch2", wantErr: true},
		{id: "prod:clusters=ch1;", wantErr: true},
		{id: "prod:users=app", wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.id, func(t *testing.T) {
			env, imported, err := ParseClickHouseImportID(c.id)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got env %q and %+v", env, imported)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if env != c.env || !slices.Equal(imported.Clusters, c.clusters) || !slices.Equal(imported.Keepers, c.keepers) {
				t.Errorf("got env %q, clusters %v, keepers %v", env, imported.Clusters, imported.Keepers)
			}
		})
	}
}

func TestClickHouseImportIDRoundTrips(t *testing.T) {
	if got := ClickHouseImportID("prod", nil, nil); got != "prod" {
		t.Errorf("expected a plain env name, got %q", got)
	}

	id := ClickHouseImportID("prod", []string{"ch2", "ch1"}, []string{"k"})
	if id != "prod:clusters=ch1,ch2;keepers=k" {
		t.Fatalf("expected sorted names, got %q", id)
	}
	env, imported, err := ParseClickHouseImportID(id)
	if err != nil || env != "prod" || !slices.Equal(imported.Clusters, []string{"ch1", "ch2"}) || !slices.Equal(imported.Keepers, []string{"k"}) {
		t.Errorf("round trip failed: %q %+v %v", env, imported, err)
	}
}

func TestSeedClickHouseImport(t *testing.T) {
	if got := SeedClickHouseImport[testEntryModel](nil, nil); got != nil {
		t.Errorf("nothing to import must keep the state null, got %v", got)
	}

	owned := map[string]testEntryModel{"mine": {From: "state"}}
	got := SeedClickHouseImport(owned, []string{"mine", "console"})
	if len(got) != 2 || got["mine"].From != "state" {
		t.Errorf("expected the owned entry kept and the listed one added, got %v", got)
	}
}

func TestValidateClickHouseImport(t *testing.T) {
	imported := ClickHouseImport{Clusters: []string{"ch1", "typo"}, Keepers: []string{"k"}}
	diags := ValidateClickHouseImport("prod", imported, []string{"ch1"}, []string{"k"})
	if len(diags.Errors()) != 1 {
		t.Fatalf("expected one error for the missing cluster, got %v", diags)
	}

	if diags := ValidateClickHouseImport("prod", imported, []string{"ch1", "typo"}, nil); len(diags.Errors()) != 1 {
		t.Errorf("expected one error for the missing keeper, got %v", diags)
	}
}
