// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDeploymentResourceTypesDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Read testing, against the generic listing of the same endpoint
			{
				Config: `
data "aria_deployment_resource_types" "test" {}

data "aria_api_list" "test" {
  path      = "/deployment/api/resource-types"
  sort      = ["name,ASC"]
  page_size = 50 # Walks several pages
}

output "same_as_generic_listing" {
  value = true

  precondition {
    condition = (
      [for type in data.aria_deployment_resource_types.test.items : type.id] ==
      [for type in data.aria_api_list.test.items : type.id]
    )
    error_message = "The types differ from the ones of the generic listing"
  }
}

output "types_are_named" {
  value = true

  precondition {
    condition     = alltrue([for type in data.aria_deployment_resource_types.test.items : length(type.name) > 0])
    error_message = "Found a resource type without a name"
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(
						"data.aria_deployment_resource_types.test", "items.#", nonZeroCount),
					resource.TestCheckResourceAttrPair(
						"data.aria_deployment_resource_types.test", "items.#",
						"data.aria_api_list.test", "total",
					),
				),
			},
		},
	})
}
