// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// Walking a listing is shared by the aria_api_list data source and by the data sources listing one
// kind of object (aria_terraform_versions, ...).

// The listing shapes the platform serves.
const (
	// {"content": [...], "totalElements": N}, the Aria Automation services.
	API_LIST_KIND_CONTENT = "content"
	// {"link": [...], "total": N}, the Orchestrator.
	API_LIST_KIND_ORCHESTRATOR = "orchestrator"
)

// The paging schemes of the listings.
const (
	// page, size and sort, the content kind outside of the IaaS API.
	apiListPagingSpring = "spring"
	// $top, $skip and $orderby, the content kind of the IaaS API (iaas/api/...).
	apiListPagingOData = "odata"
	// startIndex and maxResult, the Orchestrator kind.
	apiListPagingOrchestrator = "orchestrator"
)

// How many entries are requested per page when walking a listing.
const API_LIST_PAGE_SIZE = 100

// The arguments the walk drives itself, a caller setting them would be silently overridden.
var apiListForcedArguments = map[string][]string{
	apiListPagingSpring:       {"page", "size", "sort"},
	apiListPagingOData:        {"$top", "$skip", "$orderby"},
	apiListPagingOrchestrator: {"startIndex", "maxResult"},
}

// APIListOptions describes the listing to walk.
type APIListOptions struct {
	// Where the listing is served, with or without a leading slash.
	Path string
	// Extra arguments, the ones driving the pagination excepted.
	Query map[string][]string
	// Sorting criteria (property,asc|desc), only meaningful for the content kind.
	Sort []string
	// How many entries to request per page.
	PageSize int
	// The API version to request, an empty value for none. Left nil, the version of the service
	// serving the path is requested.
	APIVersion *string
}

// APIListResult is what walking a listing returned.
type APIListResult struct {
	Kind  string
	Items []any
	// How many entries the platform announced.
	Total int
}

// Decoded page: entries as received and how many exist in total, when the platform announces it.
type apiListPage struct {
	kind  string
	items []any
	total *int
	raw   []byte
}

// Return the kind of listing path stands for, used when the response shows neither shape: an empty
// Orchestrator listing may omit its link array.
func apiListKindFromPath(path string) string {
	if strings.HasPrefix(path, "vco/") || strings.HasPrefix(path, "vro/") {
		return API_LIST_KIND_ORCHESTRATOR
	}
	return API_LIST_KIND_CONTENT
}

// Return every entry of the listing, walking its pages.
//
// The shape of the listing is detected from the first response. Pages are requested until the
// announced total is reached, or without one until a page comes back empty. An API serving the
// same page over and over fails the walk rather than looping forever. Description names the lookup
// in the diagnostics.
func ReadAPIList(
	client *AriaClient,
	description string,
	options APIListOptions,
) (APIListResult, diag.Diagnostics) {

	diags := diag.Diagnostics{}
	result := APIListResult{Items: []any{}}

	path := strings.TrimPrefix(options.Path, "/")
	pageSize := options.PageSize
	if pageSize <= 0 {
		pageSize = API_LIST_PAGE_SIZE
	}

	// The path stays on the platform, which is the only host the token of the provider is for.
	target, err := url.Parse(path)
	if err != nil || len(target.Scheme) > 0 || len(target.Host) > 0 ||
		strings.HasPrefix(options.Path, "//") {
		diags.AddError(
			"Configuration error",
			fmt.Sprintf(
				"Unable to get %s, the path %s must be relative to the platform, without a "+
					"scheme or a host.",
				description, options.Path))
		return result, diags
	}

	if options.APIVersion == nil {
		if _, found := client.LookupVersionFromPath(path); !found {
			diags.AddError(
				"Configuration error",
				fmt.Sprintf(
					"Unable to get %s, the service serving %s is unknown, set api_version "+
						"(an empty string requests none).",
					description, path))
			return result, diags
		}
	}

	// Build the first request from the path, then follow the shape of the response.
	kind := apiListKindFromPath(path)
	page, someDiags := readAPIListPage(client, description, path, kind, options, pageSize, 0, 0)
	diags.Append(someDiags...)
	if diags.HasError() {
		return result, diags
	}
	if page.kind != kind {
		kind = page.kind
		page, someDiags = readAPIListPage(client, description, path, kind, options, pageSize, 0, 0)
		diags.Append(someDiags...)
		if diags.HasError() {
			return result, diags
		}
	}

	result.Kind = kind
	result.Items = append(result.Items, page.items...)
	// Without an announced total the walk goes on until a page comes back empty.
	announced := page.total != nil
	result.Total = len(result.Items)
	if announced {
		result.Total = *page.total
	}

	client.Debug(
		"Read %d of %d %s entries from %s",
		len(page.items), result.Total, kind, path)

	previous := page.raw
	for index := 1; len(page.items) > 0; index++ {
		if announced && len(result.Items) >= result.Total {
			break
		}
		page, someDiags = readAPIListPage(
			client,
			description,
			path,
			kind,
			options,
			pageSize,
			index,
			len(result.Items),
		)
		diags.Append(someDiags...)
		if diags.HasError() {
			return result, diags
		}

		client.Debug(
			"Read %d of %d %s entries from %s (page %d)",
			len(result.Items)+len(page.items), result.Total, kind, path, index)

		// Equal pages are how an API ignoring the paging arguments shows itself.
		if len(page.items) > 0 && bytes.Equal(previous, page.raw) {
			diags.AddError(
				"Client error",
				fmt.Sprintf(
					"Unable to get %s, the API returned %d entries of %d and then kept returning "+
						"the same page, is it honouring the paging arguments?",
					description, len(result.Items), result.Total))
			return result, diags
		}
		previous = page.raw
		result.Items = append(result.Items, page.items...)
		if !announced {
			result.Total = len(result.Items)
		}
	}

	// An API announcing more than it serves, or the listing changing during the walk.
	if announced && len(result.Items) != result.Total {
		diags.AddError(
			"Client error",
			fmt.Sprintf(
				"Unable to get %s, retrieved %d entries instead of %d announced.",
				description, len(result.Items), result.Total))
	}
	return result, diags
}

// Return the paging scheme of a listing of kind served at path.
func apiListPaging(path string, kind string) string {
	switch {
	case kind == API_LIST_KIND_ORCHESTRATOR:
		return apiListPagingOrchestrator
	case strings.HasPrefix(path, "iaas/"):
		return apiListPagingOData
	default:
		return apiListPagingSpring
	}
}

// Return the sorting criteria (property,asc|desc) as an OData $orderby (property asc|desc, ...).
func apiListODataOrderBy(criteria []string) string {
	clauses := make([]string, 0, len(criteria))
	for _, criterion := range criteria {
		property, direction, _ := strings.Cut(criterion, ",")
		clauses = append(clauses, strings.TrimSpace(property+" "+strings.ToLower(direction)))
	}
	return strings.Join(clauses, ",")
}

// Request the page of the listing starting at index (Spring paging) or at the offset entry.
func readAPIListPage(
	client *AriaClient,
	description string,
	path string,
	kind string,
	options APIListOptions,
	pageSize int,
	index int,
	offset int,
) (apiListPage, diag.Diagnostics) {

	diags := diag.Diagnostics{}
	paging := apiListPaging(path, kind)

	for _, name := range apiListForcedArguments[paging] {
		if _, found := options.Query[name]; found {
			diags.AddError(
				"Configuration error",
				fmt.Sprintf(
					"Unable to get %s, query argument %s is handled by the data source.",
					description, name))
			return apiListPage{}, diags
		}
	}

	query := url.Values{}
	for name, values := range options.Query {
		query[name] = slices.Clone(values)
	}
	switch paging {
	case apiListPagingSpring:
		query.Set("page", strconv.Itoa(index))
		query.Set("size", strconv.Itoa(pageSize))
		for _, criteria := range options.Sort {
			query.Add("sort", criteria)
		}
	case apiListPagingOData:
		query.Set("$top", strconv.Itoa(pageSize))
		query.Set("$skip", strconv.Itoa(offset))
		if len(options.Sort) > 0 {
			query.Set("$orderby", apiListODataOrderBy(options.Sort))
		}
	case apiListPagingOrchestrator:
		query.Set("startIndex", strconv.Itoa(offset))
		query.Set("maxResult", strconv.Itoa(pageSize))
	}

	var request *resty.Request
	if options.APIVersion == nil {
		request = client.R(path)
	} else {
		request = client.ClientForPath(path).R()
		if len(*options.APIVersion) > 0 {
			request.SetQueryParam("apiVersion", *options.APIVersion)
		}
	}
	response, err := request.SetQueryParamsFromValues(query).Get(path)
	err = client.HandleAPIResponse(response, err, []int{200})
	if err != nil {
		diags.AddError(
			"Client error",
			fmt.Sprintf("Unable to get %s, got error: %s", description, err))
		return apiListPage{}, diags
	}

	page, err := decodeAPIListPage(response.Body(), apiListKindFromPath(path))
	if err != nil {
		diags.AddError(
			"Client error",
			fmt.Sprintf("Unable to get %s, got error: %s", description, err))
	}
	return page, diags
}

// Decode a page, detecting its shape from the keys of the response. Fallback names the shape of an
// empty response.
func decodeAPIListPage(body []byte, fallback string) (apiListPage, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err != nil {
		return apiListPage{}, fmt.Errorf("response is not a JSON object: %w", err)
	}

	page := apiListPage{kind: fallback, raw: body}
	itemsKey, totalKey := "content", "totalElements"
	if _, found := envelope["content"]; found {
		page.kind = API_LIST_KIND_CONTENT
	} else if _, found := envelope["link"]; found {
		page.kind = API_LIST_KIND_ORCHESTRATOR
		itemsKey, totalKey = "link", "total"
	} else if fallback == API_LIST_KIND_ORCHESTRATOR {
		itemsKey, totalKey = "link", "total"
	} else if len(envelope) > 0 {
		return apiListPage{}, fmt.Errorf(
			"response has neither content nor link entries, keys are: %s",
			strings.Join(slices.Sorted(maps.Keys(envelope)), ", "))
	}

	if rawItems, found := envelope[itemsKey]; found && string(rawItems) != "null" {
		decoder := json.NewDecoder(bytes.NewReader(rawItems))
		decoder.UseNumber()
		if err := decoder.Decode(&page.items); err != nil {
			return apiListPage{}, fmt.Errorf("%s is not an array: %w", itemsKey, err)
		}
	}
	if page.items == nil {
		page.items = []any{}
	}

	if rawTotal, found := envelope[totalKey]; found {
		var total int
		if err := json.Unmarshal(rawTotal, &total); err != nil {
			return apiListPage{}, fmt.Errorf("%s is not an integer: %w", totalKey, err)
		}
		page.total = &total
	}
	return page, nil
}
