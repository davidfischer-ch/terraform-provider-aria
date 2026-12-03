// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"strings"
	"testing"
)

func TestRegionIdFromLinks(t *testing.T) {
	cases := map[string]struct {
		links map[string]LinkAPIModel
		want  string
	}{
		"region link":      {map[string]LinkAPIModel{"region": {Href: "/iaas/api/regions/abc-123"}}, "abc-123"},
		"no region link":   {map[string]LinkAPIModel{"self": {Href: "/iaas/api/x/1"}}, ""},
		"no links":         {nil, ""},
		"href without dir": {map[string]LinkAPIModel{"region": {Href: "abc"}}, "abc"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := RegionIdFromLinks(c.links); got != c.want {
				t.Errorf("RegionIdFromLinks() = %q, want %q", got, c.want)
			}
		})
	}
}

func TestSelectInRegionOnlyMatchesTheWholeIdentifier(t *testing.T) {
	// The module this replaces compared the end of the link, an identifier ending the same way as
	// another one is not the same region.
	entries := []FlavorProfileAPIModel{
		{Name: "other", Links: map[string]LinkAPIModel{"region": {Href: "/iaas/api/regions/xabc"}}},
		{Name: "wanted", Links: map[string]LinkAPIModel{"region": {Href: "/iaas/api/regions/abc"}}},
	}
	match, diags := SelectInRegion(
		entries, "abc", "test",
		func(entry FlavorProfileAPIModel) map[string]LinkAPIModel { return entry.Links },
		func(entry FlavorProfileAPIModel) string { return entry.Name })
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags.Errors())
	}
	if match.Name != "wanted" {
		t.Errorf("match = %q, want wanted", match.Name)
	}
}

func TestSelectInRegionNamesTheAmbiguousEntries(t *testing.T) {
	link := map[string]LinkAPIModel{"region": {Href: "/iaas/api/regions/abc"}}
	entries := []FlavorProfileAPIModel{{Name: "b", Links: link}, {Name: "a", Links: link}}
	_, diags := SelectInRegion(
		entries, "abc", "Flavor profile",
		func(entry FlavorProfileAPIModel) map[string]LinkAPIModel { return entry.Links },
		func(entry FlavorProfileAPIModel) string { return entry.Name })
	if !diags.HasError() {
		t.Fatal("want an error")
	}
	if detail := diags.Errors()[0].Detail(); !strings.Contains(detail, `["b", "a"]`) {
		t.Errorf("detail = %q, want both names", detail)
	}
}

func TestFlavorProfileFromAPINamesTheInstanceType(t *testing.T) {
	var raw FlavorProfileAPIModel
	raw.FlavorMappings.Mapping = map[string]FlavorMappingAPIModel{
		"a": {InstanceType: "from-instance-type", Name: "ignored"},
		"b": {Name: "from-name"},
	}
	var model FlavorProfileDataSourceModel
	model.FromAPI(raw)
	if got := model.FlavorMappings["a"].InstanceType; got != "from-instance-type" {
		t.Errorf("a = %q, want from-instance-type", got)
	}
	if got := model.FlavorMappings["b"].InstanceType; got != "from-name" {
		t.Errorf("b = %q, want from-name", got)
	}
}

func TestDecodeAPIListItemsKeepsLargeIntegers(t *testing.T) {
	items := []any{map[string]any{"id": "x"}}
	entries, err := DecodeAPIListItems[TagAPIModel](items)
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries = %v, err = %v", entries, err)
	}
	if _, err := DecodeAPIListItems[TagAPIModel]([]any{"not an object"}); err == nil {
		t.Error("want an error decoding a string as a tag")
	}
}
