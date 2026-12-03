// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCatalogTypesDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Read testing, each type being the one the single type data source returns
			{
				Config: `
data "aria_catalog_types" "test" {}

data "aria_catalog_type" "abx_actions" {
  id = "com.vmw.abx.actions"
}

data "aria_api_list" "test" {
  path      = "/catalog/api/types"
  sort      = ["name,ASC"]
  page_size = 2 # Walks several pages
}

locals {
  abx_actions = one([
    for type in data.aria_catalog_types.test.items : type if type.id == "com.vmw.abx.actions"
  ])
}

output "same_as_generic_listing" {
  value = true

  precondition {
    condition = (
      [for type in data.aria_catalog_types.test.items : type.id] ==
      [for type in data.aria_api_list.test.items : type.id]
    )
    error_message = "The types differ from the ones of the generic listing"
  }
}

output "same_as_catalog_type" {
  value = true

  precondition {
    condition = (
      local.abx_actions.name == data.aria_catalog_type.abx_actions.name &&
      local.abx_actions.base_uri == data.aria_catalog_type.abx_actions.base_uri &&
      local.abx_actions.icon_id == data.aria_catalog_type.abx_actions.icon_id
    )
    error_message = "The listed type differs from the one the catalog type data source returns"
  }
}

output "abx_actions_name" {
  value = local.abx_actions.name
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckOutput("abx_actions_name", "Extensibility actions"),
					resource.TestCheckResourceAttrPair(
						"data.aria_catalog_types.test", "items.#",
						"data.aria_api_list.test", "total",
					),
				),
			},
		},
	})
}
