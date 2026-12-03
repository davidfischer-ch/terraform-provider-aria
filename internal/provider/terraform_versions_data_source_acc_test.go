// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccTerraformVersionsDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Read testing, against the generic listing of the same endpoint
			{
				Config: `
data "aria_terraform_versions" "test" {}

data "aria_api_list" "test" {
  path = "/blueprint/api/blueprint-integrations/terraform/versions"
  sort = ["version,ASC"]
}

output "same_as_generic_listing" {
  value = true

  precondition {
    condition = (
      length(data.aria_terraform_versions.test.items) == data.aria_api_list.test.total &&
      [for version in data.aria_terraform_versions.test.items : version.id] ==
      [for version in data.aria_api_list.test.items : version.id]
    )
    error_message = "The versions differ from the ones of the generic listing"
  }
}

output "versions" {
  value = data.aria_terraform_versions.test.items
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"data.aria_terraform_versions.test", "items.#",
						"data.aria_api_list.test", "total",
					),
				),
			},
		},
	})
}
