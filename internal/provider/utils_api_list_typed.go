// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// LinkAPIModel describes a HATEOAS link of an entity.
type LinkAPIModel struct {
	Href  string   `json:"href"`
	Hrefs []string `json:"hrefs"`
}

// TagEntryModel describes a tag listed by a data source.
type TagEntryModel struct {
	Key   string `tfsdk:"key"`
	Value string `tfsdk:"value"`
}

// Return the tags in the shape data sources expose them, never nil.
func TagEntriesFromAPI(raw []TagAPIModel) []TagEntryModel {
	tags := make([]TagEntryModel, 0, len(raw))
	for _, tag := range raw {
		tags = append(tags, TagEntryModel{Key: tag.Key, Value: tag.Value})
	}
	return tags
}

// Return the identifier of the region an entity is defined in, from the link it holds to it (for
// instance /iaas/api/regions/2c7bc2c8-0d2c-4eb7-9c8f-f2d7bd3a5b13). Empty when it holds none.
func RegionIdFromLinks(links map[string]LinkAPIModel) string {
	link, found := links["region"]
	if !found {
		return ""
	}
	return link.Href[strings.LastIndex(link.Href, "/")+1:]
}

// Return every entry of the listing as T, walking its pages. Description names the lookup in the
// diagnostics.
func ReadAPIListAs[T any](
	client *AriaClient,
	description string,
	options APIListOptions,
) ([]T, diag.Diagnostics) {

	result, diags := ReadAPIList(client, description, options)
	if diags.HasError() {
		return nil, diags
	}

	entries, err := DecodeAPIListItems[T](result.Items)
	if err != nil {
		diags.AddError(
			"Client error",
			fmt.Sprintf("Unable to get %s, got error: %s", description, err))
	}
	return entries, diags
}

// Return the entries of a listing as T, they were decoded from JSON in the first place.
func DecodeAPIListItems[T any](items []any) ([]T, error) {
	raw, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	entries := []T{}
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// Return the entries defined in the region.
func FilterInRegion[T any](
	entries []T,
	regionId string,
	links func(T) map[string]LinkAPIModel,
) []T {

	matches := []T{}
	for _, entry := range entries {
		if RegionIdFromLinks(links(entry)) == regionId {
			matches = append(matches, entry)
		}
	}
	return matches
}

// Return the sole entry defined in the region. Description names the lookup in the diagnostics.
func SelectInRegion[T any](
	entries []T,
	regionId string,
	description string,
	links func(T) map[string]LinkAPIModel,
	name func(T) string,
) (T, diag.Diagnostics) {

	diags := diag.Diagnostics{}
	matches := FilterInRegion(entries, regionId, links)
	if len(matches) == 1 {
		return matches[0], diags
	}

	names := make([]string, 0, len(matches))
	for _, match := range matches {
		names = append(names, fmt.Sprintf("%q", name(match)))
	}
	diags.AddError(
		"Client error",
		fmt.Sprintf(
			"Unable to get %s, found %d matching of %d in total, expected exactly 1: [%s].",
			description, len(matches), len(entries), strings.Join(names, ", ")))

	var none T
	return none, diags
}
