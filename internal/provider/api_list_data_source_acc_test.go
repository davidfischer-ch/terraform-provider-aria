// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"net/http"
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Walks a listing served by a fake API through a real Terraform, which is what exercises the way
// the dynamic `items` travels between the provider and Terraform: nulls, nested objects and lists,
// numbers wider than 53 bits. The platform itself is not needed.
func TestAccAPIListDataSourceAgainstFakeAPI(t *testing.T) {
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/iaas/api/things" {
			writeJSONStatus(w, http.StatusNotFound, map[string]any{})
			return
		}
		entries := []any{
			map[string]any{
				"id":     "first",
				"count":  12345678901234567,
				"parent": nil,
				"tags":   []any{map[string]any{"key": "vlan_id", "value": "42"}},
				"nested": map[string]any{"enabled": true},
			},
			map[string]any{
				"id":     "second",
				"count":  2.5,
				"parent": "first",
				"tags":   []any{},
				"extra":  "only here",
			},
			map[string]any{"id": "third"},
		}
		// The IaaS API pages with $top and $skip.
		skip, _ := strconv.Atoi(r.URL.Query().Get("$skip"))
		top, _ := strconv.Atoi(r.URL.Query().Get("$top"))
		start, end := min(skip, len(entries)), min(skip+top, len(entries))
		writeJSONStatus(w, http.StatusOK, map[string]any{
			"content":       entries[start:end],
			"totalElements": len(entries),
		})
	})
	t.Setenv("ARIA_HOST", server.URL)
	t.Setenv("ARIA_ACCESS_TOKEN", "fake-token")
	t.Setenv("ARIA_REFRESH_TOKEN", "")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
data "aria_api_list" "test" {
  path      = "/iaas/api/things"
  page_size = 2
  sort      = ["name,ASC"]
}

output "ids" {
  value = join(",", [for item in data.aria_api_list.test.items : item.id])
}

output "vlan" {
  value = data.aria_api_list.test.items[0].tags[0].value
}

output "parents" {
  value = join(",", [for item in data.aria_api_list.test.items : coalesce(try(item.parent, null), "none")])
}

output "big" {
  value = format("%d", data.aria_api_list.test.items[0].count)
}

output "fraction" {
  value = tostring(data.aria_api_list.test.items[1].count)
}

output "extra" {
  value = join(",", [for item in data.aria_api_list.test.items : coalesce(try(item.extra, null), "none")])
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.aria_api_list.test", "kind", "content"),
					resource.TestCheckResourceAttr("data.aria_api_list.test", "total", "3"),
					resource.TestCheckOutput("vlan", "42"),
					resource.TestCheckOutput("big", "12345678901234567"),
					resource.TestCheckOutput("fraction", "2.5"),
					resource.TestCheckOutput("extra", "none,only here,none"),
					resource.TestCheckOutput("ids", "first,second,third"),
					resource.TestCheckOutput("parents", "none,first,none"),
				),
			},
		},
	})
}

func TestAccAPIListDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Read testing of a listing of the platform, walking several pages of it
			{
				Config: `
data "aria_api_list" "types" {
  path      = "/catalog/api/types"
  sort      = ["name,ASC"]
  page_size = 2
}

data "aria_api_list" "whole" {
  path = "/catalog/api/types"
  sort = ["name,ASC"]
}

output "same_whatever_the_page_size" {
  value = true

  precondition {
    condition = (
      [for type in data.aria_api_list.types.items : type.id] ==
      [for type in data.aria_api_list.whole.items : type.id]
    )
    error_message = "The size of the pages changes the entries"
  }
}

output "abx_actions_name" {
  value = one([for type in data.aria_api_list.types.items : type.name if type.id == "com.vmw.abx.actions"])
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.aria_api_list.types", "kind", "content"),
					resource.TestMatchResourceAttr("data.aria_api_list.types", "total", nonZeroCount),
					resource.TestCheckResourceAttrPair(
						"data.aria_api_list.types", "total",
						"data.aria_api_list.whole", "total",
					),
					resource.TestCheckOutput("abx_actions_name", "Extensibility actions"),
				),
			},
			// Read testing of an Orchestrator listing, the fixture workflow being one of them
			{
				Config: `
variable "test_workflow_id" {
  description = "Workflow expected to be listed."
  type        = string
}

data "aria_api_list" "workflows" {
  path      = "/vco/api/workflows"
  page_size = 20
}

output "has_workflow" {
  value = anytrue([
    for link in data.aria_api_list.workflows.items : strcontains(link.href, var.test_workflow_id)
  ])
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.aria_api_list.workflows", "kind", "orchestrator"),
					resource.TestMatchResourceAttr("data.aria_api_list.workflows", "total", nonZeroCount),
					resource.TestCheckOutput("has_workflow", "true"),
				),
			},
			// The pagination is not the caller's to drive
			{
				Config: `
data "aria_api_list" "test" {
  path  = "/catalog/api/types"
  query = { page = ["3"] }
}`,
				ExpectError: regexp.MustCompile(`query\s+argument\s+page\s+is\s+handled`),
			},
			// A service the provider does not know requires its API version
			{
				Config: `
data "aria_api_list" "test" {
  path = "/mystery/api/things"
}`,
				ExpectError: regexp.MustCompile(`set\s+api_version`),
			},
		},
	})
}
