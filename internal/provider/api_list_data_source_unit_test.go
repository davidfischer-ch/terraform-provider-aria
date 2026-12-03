// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// A fake listing serving entries by page, recording the queries it received.
type fakeListing struct {
	t       *testing.T
	entries []any
	kind    string
	// Entries announced, negative to omit the total.
	announced int
	// Ignore the paging arguments, as a broken API would.
	stuck bool
	// The most entries served per page whatever the size requested, zero for no limit.
	pageLimit int

	mutex   sync.Mutex
	queries []url.Values
}

func (self *fakeListing) handler(w http.ResponseWriter, r *http.Request) {
	self.mutex.Lock()
	self.queries = append(self.queries, r.URL.Query())
	self.mutex.Unlock()

	query := r.URL.Query()
	start, size := 0, len(self.entries)
	key, totalKey := "content", "totalElements"
	if self.kind == API_LIST_KIND_ORCHESTRATOR {
		key, totalKey = "link", "total"
		start, _ = strconv.Atoi(query.Get("startIndex"))
		size, _ = strconv.Atoi(query.Get("maxResult"))
	} else if strings.HasPrefix(r.URL.Path, "/iaas/") {
		// The IaaS API pages with $top and $skip, and ignores page and size.
		start, _ = strconv.Atoi(query.Get("$skip"))
		if query.Get("$top") != "" {
			size, _ = strconv.Atoi(query.Get("$top"))
		}
	} else if query.Get("size") != "" {
		size, _ = strconv.Atoi(query.Get("size"))
		if self.pageLimit > 0 {
			size = min(size, self.pageLimit)
		}
		page, _ := strconv.Atoi(query.Get("page"))
		start = page * size
	}
	if self.stuck {
		start = 0
	}

	page := []any{}
	for index := start; index < len(self.entries) && len(page) < size; index++ {
		page = append(page, self.entries[index])
	}
	body := map[string]any{key: page}
	if self.announced >= 0 {
		body[totalKey] = self.announced
	}
	writeJSONStatus(w, http.StatusOK, body)
}

func newFakeListing(t *testing.T, kind string, count int) (*fakeListing, string) {
	t.Helper()
	listing := &fakeListing{t: t, kind: kind, announced: count}
	for index := range count {
		listing.entries = append(listing.entries, map[string]any{
			"id":    "id-" + strconv.Itoa(index),
			"index": index,
		})
	}
	server := newFakeAPI(t, listing.handler)
	return listing, server.URL
}

func TestJSONToValueMirrorsJSONDecode(t *testing.T) {
	var document any
	decoder := json.NewDecoder(strings.NewReader(
		`[{"a": 1, "b": "x", "c": [true, null], "d": {"e": 12345678901234567}}, []]`))
	decoder.UseNumber()
	if err := decoder.Decode(&document); err != nil {
		t.Fatal(err)
	}

	value, diags := JSONToValue(t.Context(), document)
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags.Errors())
	}

	tuple, ok := value.(types.Tuple)
	if !ok || len(tuple.Elements()) != 2 {
		t.Fatalf("value = %v, want a tuple of 2 elements", value)
	}
	object, ok := tuple.Elements()[0].(types.Object)
	if !ok {
		t.Fatalf("first element = %v, want an object", tuple.Elements()[0])
	}
	attributes := object.Attributes()
	if got := attributes["b"]; !got.Equal(types.StringValue("x")) {
		t.Errorf("b = %v, want x", got)
	}
	// Integers beyond 2^53 survive the conversion.
	nested, _ := attributes["d"].(types.Object)
	number, _ := nested.Attributes()["e"].(types.Number)
	if got := number.ValueBigFloat().Text('f', 0); got != "12345678901234567" {
		t.Errorf("d.e = %s, want 12345678901234567", got)
	}
	list, _ := attributes["c"].(types.Tuple)
	elements := list.Elements()
	if len(elements) != 2 {
		t.Fatalf("c = %v, want [true, null]", list)
	}
	if null, ok := elements[1].(types.Dynamic); !ok || !null.IsNull() {
		t.Errorf("c[1] = %v, want a null", elements[1])
	}
}

func TestDecodeAPIListPage(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		fallback string
		kind     string
		count    int
		total    int // -1 when not announced
		wantErr  bool
	}{
		{"content", `{"content": [{"a": 1}], "totalElements": 7}`, "content", "content", 1, 7, false},
		{"content without total", `{"content": [{"a": 1}]}`, "content", "content", 1, -1, false},
		{"orchestrator", `{"link": [{"href": "x"}], "total": 3}`, "content", "orchestrator", 1, 3, false},
		{"empty orchestrator", `{"total": 0}`, "orchestrator", "orchestrator", 0, 0, false},
		{"empty content", `{"content": [], "totalElements": 0}`, "content", "content", 0, 0, false},
		{"null content", `{"content": null, "totalElements": 0}`, "content", "content", 0, 0, false},
		{"unknown shape", `{"items": []}`, "content", "", 0, 0, true},
		{"not an object", `[1, 2]`, "content", "", 0, 0, true},
		{"content not an array", `{"content": 3}`, "content", "", 0, 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			page, err := decodeAPIListPage([]byte(c.body), c.fallback)
			if (err != nil) != c.wantErr {
				t.Fatalf("error = %v, want error: %v", err, c.wantErr)
			}
			if c.wantErr {
				return
			}
			if page.kind != c.kind || len(page.items) != c.count {
				t.Errorf("kind = %q, count = %d, want %q and %d", page.kind, len(page.items), c.kind, c.count)
			}
			if c.total < 0 && page.total != nil {
				t.Errorf("total = %d, want none", *page.total)
			}
			if c.total >= 0 && (page.total == nil || *page.total != c.total) {
				t.Errorf("total = %v, want %d", page.total, c.total)
			}
		})
	}
}

func TestReadAPIListWalksEveryContentPage(t *testing.T) {
	listing, host := newFakeListing(t, API_LIST_KIND_CONTENT, 7)
	client := newTestClient(t, host)

	result, diags := ReadAPIList(client, "test", APIListOptions{
		Path:     "/catalog/api/things",
		Query:    map[string][]string{"$filter": {"name eq 'a'"}},
		Sort:     []string{"name,ASC", "id,DESC"},
		PageSize: 3,
	})
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags.Errors())
	}
	if result.Kind != API_LIST_KIND_CONTENT || len(result.Items) != 7 || result.Total != 7 {
		t.Fatalf("kind = %q, items = %d, total = %d", result.Kind, len(result.Items), result.Total)
	}
	for index, item := range result.Items {
		entry, _ := item.(map[string]any)
		if entry["id"] != "id-"+strconv.Itoa(index) {
			t.Errorf("item %d = %v, want id-%d", index, entry, index)
		}
	}

	if len(listing.queries) != 3 {
		t.Fatalf("requests = %d, want 3 pages of 3, 3 and 1", len(listing.queries))
	}
	last := listing.queries[2]
	if last.Get("page") != "2" || last.Get("size") != "3" {
		t.Errorf("last query = %v, want page 2 of size 3", last)
	}
	if got := last["sort"]; len(got) != 2 || got[0] != "name,ASC" || got[1] != "id,DESC" {
		t.Errorf("sort = %v, want both criteria", got)
	}
	if last.Get("$filter") != "name eq 'a'" {
		t.Errorf("$filter = %q, want it forwarded", last.Get("$filter"))
	}
	// The API version of the service is sent, as for every other call.
	if last.Get("apiVersion") != CATALOG_API_VERSION {
		t.Errorf("apiVersion = %q, want %q", last.Get("apiVersion"), CATALOG_API_VERSION)
	}
}

func TestReadAPIListPagesIaaSWithODataArguments(t *testing.T) {
	listing, host := newFakeListing(t, API_LIST_KIND_CONTENT, 7)
	client := newTestClient(t, host)

	result, diags := ReadAPIList(client, "test", APIListOptions{
		Path:     "/iaas/api/things",
		Sort:     []string{"name,ASC", "id,DESC", "region"},
		PageSize: 3,
	})
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags.Errors())
	}
	if result.Kind != API_LIST_KIND_CONTENT || len(result.Items) != 7 || result.Total != 7 {
		t.Fatalf("kind = %q, items = %d, total = %d", result.Kind, len(result.Items), result.Total)
	}
	for index, item := range result.Items {
		entry, _ := item.(map[string]any)
		if entry["id"] != "id-"+strconv.Itoa(index) {
			t.Errorf("item %d = %v, want id-%d", index, entry, index)
		}
	}

	if len(listing.queries) != 3 {
		t.Fatalf("requests = %d, want 3 pages of 3, 3 and 1", len(listing.queries))
	}
	last := listing.queries[2]
	if last.Get("$skip") != "6" || last.Get("$top") != "3" {
		t.Errorf("last query = %v, want $skip 6 and $top 3", last)
	}
	if got := last["$orderby"]; len(got) != 1 || got[0] != "name asc,id desc,region" {
		t.Errorf("$orderby = %v, want the sorting criteria in OData syntax", got)
	}
	for _, name := range []string{"page", "size", "sort"} {
		if last.Has(name) {
			t.Errorf("query = %v, want no %s", last, name)
		}
	}
}

func TestReadAPIListWalksOrchestratorLinks(t *testing.T) {
	listing, host := newFakeListing(t, API_LIST_KIND_ORCHESTRATOR, 5)
	client := newTestClient(t, host)

	result, diags := ReadAPIList(client, "test", APIListOptions{
		Path:     "vco/api/workflows",
		Query:    map[string][]string{"conditions": {"name=abc"}},
		PageSize: 2,
	})
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags.Errors())
	}
	if result.Kind != API_LIST_KIND_ORCHESTRATOR || len(result.Items) != 5 {
		t.Fatalf("kind = %q, items = %d, want orchestrator and 5", result.Kind, len(result.Items))
	}
	if len(listing.queries) != 3 {
		t.Fatalf("requests = %d, want 3", len(listing.queries))
	}
	if got := listing.queries[2].Get("startIndex"); got != "4" {
		t.Errorf("startIndex = %q, want 4", got)
	}
	if got := listing.queries[2].Get("conditions"); got != "name=abc" {
		t.Errorf("conditions = %q, want it forwarded", got)
	}
}

func TestReadAPIListDetectsOrchestratorShapeOutsideKnownPrefixes(t *testing.T) {
	// Path suggests content, the response holds link: the first page is requested again with the
	// arguments of the right kind.
	listing, host := newFakeListing(t, API_LIST_KIND_ORCHESTRATOR, 3)
	client := newTestClient(t, host)

	version := ""
	result, diags := ReadAPIList(client, "test", APIListOptions{
		Path:       "gateway/things",
		PageSize:   2,
		APIVersion: &version,
	})
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags.Errors())
	}
	if result.Kind != API_LIST_KIND_ORCHESTRATOR || len(result.Items) != 3 {
		t.Fatalf("kind = %q, items = %d, want orchestrator and 3", result.Kind, len(result.Items))
	}
	if got := listing.queries[1].Get("maxResult"); got != "2" {
		t.Errorf("second request maxResult = %q, want 2", got)
	}
}

func TestReadAPIListWithoutAnnouncedTotal(t *testing.T) {
	listing, host := newFakeListing(t, API_LIST_KIND_CONTENT, 5)
	listing.announced = -1
	client := newTestClient(t, host)

	result, diags := ReadAPIList(client, "test", APIListOptions{Path: "catalog/api/x", PageSize: 2})
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags.Errors())
	}
	if len(result.Items) != 5 || result.Total != 5 {
		t.Errorf("items = %d, total = %d, want 5 and 5", len(result.Items), result.Total)
	}
}

// A page shorter than requested ends no walk without a total: the API may serve smaller pages.
func TestReadAPIListWithoutAnnouncedTotalWalksPastShortPages(t *testing.T) {
	listing, host := newFakeListing(t, API_LIST_KIND_CONTENT, 5)
	listing.announced = -1
	listing.pageLimit = 2
	client := newTestClient(t, host)

	result, diags := ReadAPIList(client, "test", APIListOptions{Path: "catalog/api/x", PageSize: 3})
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags.Errors())
	}
	if len(result.Items) != 5 || result.Total != 5 {
		t.Errorf("items = %d, total = %d, want 5 and 5", len(result.Items), result.Total)
	}
}

func TestReadAPIListEmpty(t *testing.T) {
	_, host := newFakeListing(t, API_LIST_KIND_CONTENT, 0)
	client := newTestClient(t, host)

	result, diags := ReadAPIList(client, "test", APIListOptions{Path: "catalog/api/x"})
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags.Errors())
	}
	if len(result.Items) != 0 || result.Total != 0 || result.Items == nil {
		t.Errorf("items = %v, total = %d, want an empty list", result.Items, result.Total)
	}
}

func TestReadAPIListFailsWhenTheAPIKeepsServingTheSamePage(t *testing.T) {
	listing, host := newFakeListing(t, API_LIST_KIND_CONTENT, 6)
	listing.stuck = true
	client := newTestClient(t, host)

	_, diags := ReadAPIList(client, "test", APIListOptions{Path: "catalog/api/x", PageSize: 2})
	if !diags.HasError() {
		t.Fatal("read succeeded, want an error about the repeated page")
	}
	if !strings.Contains(diags.Errors()[0].Detail(), "same page") {
		t.Errorf("detail = %q, want it to mention the repeated page", diags.Errors()[0].Detail())
	}
}

func TestReadAPIListFailsWhenFewerEntriesThanAnnounced(t *testing.T) {
	listing, host := newFakeListing(t, API_LIST_KIND_CONTENT, 3)
	listing.announced = 5
	client := newTestClient(t, host)

	_, diags := ReadAPIList(client, "test", APIListOptions{Path: "catalog/api/x", PageSize: 2})
	if !diags.HasError() {
		t.Fatal("read succeeded, want an error about the missing entries")
	}
	if !strings.Contains(diags.Errors()[0].Detail(), "3 entries instead of 5") {
		t.Errorf("detail = %q, want the counts", diags.Errors()[0].Detail())
	}
}

func TestReadAPIListRefusesPaginationArguments(t *testing.T) {
	cases := map[string]struct {
		path     string
		argument string
	}{
		"content page":      {"catalog/api/x", "page"},
		"content sort":      {"catalog/api/x", "sort"},
		"orchestrator size": {"vco/api/x", "maxResult"},
		"iaas offset":       {"iaas/api/x", "$skip"},
		"iaas sort":         {"iaas/api/x", "$orderby"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			listing, host := newFakeListing(t, API_LIST_KIND_CONTENT, 1)
			client := newTestClient(t, host)

			_, diags := ReadAPIList(client, "test", APIListOptions{
				Path:  c.path,
				Query: map[string][]string{c.argument: {"1"}},
			})
			if !diags.HasError() {
				t.Fatal("read succeeded, want a configuration error")
			}
			if !strings.Contains(diags.Errors()[0].Detail(), c.argument) {
				t.Errorf("detail = %q, want it to name %s", diags.Errors()[0].Detail(), c.argument)
			}
			if len(listing.queries) != 0 {
				t.Errorf("requests = %d, want none", len(listing.queries))
			}
		})
	}
}

func TestReadAPIListRefusesUnknownServiceWithoutAPIVersion(t *testing.T) {
	listing, host := newFakeListing(t, API_LIST_KIND_CONTENT, 1)
	client := newTestClient(t, host)

	_, diags := ReadAPIList(client, "test", APIListOptions{Path: "mystery/api/things"})
	if !diags.HasError() || !strings.Contains(diags.Errors()[0].Detail(), "api_version") {
		t.Fatalf("diags = %v, want an error asking for api_version", diags)
	}
	if len(listing.queries) != 0 {
		t.Errorf("requests = %d, want none", len(listing.queries))
	}
}

// The path stays on the platform: the token of the provider never reaches another host.
func TestReadAPIListRefusesPathNamingAHost(t *testing.T) {
	platform, host := newFakeListing(t, API_LIST_KIND_CONTENT, 1)
	foreign, foreignURL := newFakeListing(t, API_LIST_KIND_CONTENT, 1)
	foreignHost := strings.TrimPrefix(foreignURL, "http://")
	client := newTestClient(t, host)

	version := ""
	for _, path := range []string{
		foreignURL + "/iaas/api/x",
		"//" + foreignHost + "/iaas/api/x",
		"///" + foreignHost + "/iaas/api/x",
	} {
		_, diags := ReadAPIList(client, "test", APIListOptions{Path: path, APIVersion: &version})
		if !diags.HasError() || diags.Errors()[0].Summary() != "Configuration error" {
			t.Errorf("path %s: diags = %v, want a configuration error", path, diags)
		}
	}
	if len(platform.queries) != 0 || len(foreign.queries) != 0 {
		t.Errorf(
			"requests = %d to the platform and %d to the foreign host, want none",
			len(platform.queries), len(foreign.queries))
	}
}

func TestReadAPIListSendsGivenAPIVersion(t *testing.T) {
	listing, host := newFakeListing(t, API_LIST_KIND_CONTENT, 1)
	client := newTestClient(t, host)

	version := "2030-01-01"
	_, diags := ReadAPIList(client, "test", APIListOptions{
		Path:       "mystery/api/things",
		APIVersion: &version,
	})
	if diags.HasError() {
		t.Fatalf("unexpected error: %v", diags.Errors())
	}
	if got := listing.queries[0].Get("apiVersion"); got != version {
		t.Errorf("apiVersion = %q, want %q", got, version)
	}
}

func TestReadAPIListReportsAPIErrors(t *testing.T) {
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSONStatus(w, http.StatusForbidden, map[string]any{"message": "nope"})
	})
	client := newTestClient(t, server.URL)

	_, diags := ReadAPIList(client, "test", APIListOptions{Path: "catalog/api/x"})
	if !diags.HasError() || !strings.Contains(diags.Errors()[0].Detail(), "403") {
		t.Fatalf("diags = %v, want the 403", diags)
	}
}

// readAPIListDataSource runs the data source against the API served at host.
func readAPIListDataSource(
	t *testing.T,
	host string,
	model APIListDataSourceModel,
) (APIListDataSourceModel, datasource.ReadResponse) {
	t.Helper()
	ctx := t.Context()

	source, ok := NewAPIListDataSource().(*APIListDataSource)
	if !ok {
		t.Fatal("NewAPIListDataSource() did not return *APIListDataSource")
	}
	source.client = newTestClient(t, host)

	schema := APIListDataSourceSchema()
	model.Kind = types.StringNull()
	model.Total = types.Int64Null()
	model.Items = types.DynamicNull()

	configState := tfsdk.State{Schema: schema}
	if diags := configState.Set(ctx, &model); diags.HasError() {
		t.Fatalf("config.Set: %v", diags.Errors())
	}
	req := datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: configState.Raw}}
	resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
	source.Read(ctx, req, &resp)

	var out APIListDataSourceModel
	if !resp.Diagnostics.HasError() {
		if diags := resp.State.Get(ctx, &out); diags.HasError() {
			t.Fatalf("state.Get: %v", diags.Errors())
		}
	}
	return out, resp
}

func TestAPIListDataSourceRead(t *testing.T) {
	_, host := newFakeListing(t, API_LIST_KIND_CONTENT, 4)

	query, _ := types.MapValue(
		types.ListType{ElemType: types.StringType},
		map[string]attr.Value{
			"$filter": types.ListValueMust(types.StringType, []attr.Value{types.StringValue("x")}),
		})
	out, resp := readAPIListDataSource(t, host, APIListDataSourceModel{
		Path:       types.StringValue("/iaas/api/things"),
		Query:      query,
		Sort:       types.ListValueMust(types.StringType, []attr.Value{types.StringValue("name,ASC")}),
		PageSize:   types.Int64Value(3),
		APIVersion: types.StringNull(),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error: %v", resp.Diagnostics.Errors())
	}

	if out.Kind.ValueString() != API_LIST_KIND_CONTENT {
		t.Errorf("kind = %q, want content", out.Kind.ValueString())
	}
	if out.Total.ValueInt64() != 4 {
		t.Errorf("total = %d, want 4", out.Total.ValueInt64())
	}
	items, ok := out.Items.UnderlyingValue().(types.Tuple)
	if !ok || len(items.Elements()) != 4 {
		t.Fatalf("items = %v, want a tuple of 4 objects", out.Items)
	}
	last, _ := items.Elements()[3].(types.Object)
	if got := last.Attributes()["id"]; !got.Equal(types.StringValue("id-3")) {
		t.Errorf("last id = %v, want id-3", got)
	}
}

func TestAPIListDataSourceReadSurfacesErrors(t *testing.T) {
	_, host := newFakeListing(t, API_LIST_KIND_CONTENT, 1)

	_, resp := readAPIListDataSource(t, host, APIListDataSourceModel{
		Path: types.StringValue("catalog/api/x"),
		Query: types.MapValueMust(
			types.ListType{ElemType: types.StringType},
			map[string]attr.Value{
				"page": types.ListValueMust(
					types.StringType,
					[]attr.Value{types.StringValue("1")},
				),
			},
		),
		Sort:       types.ListNull(types.StringType),
		PageSize:   types.Int64Null(),
		APIVersion: types.StringNull(),
	})
	if !resp.Diagnostics.HasError() {
		t.Fatal("read succeeded, want the configuration error")
	}
}
