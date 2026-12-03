// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccFlavorProfileDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Read testing, against the generic listing of the same endpoint
			{
				Config: testRegionHCL + `
data "aria_flavor_profile" "test" {
  region_id = local.region_id
}

locals {
  listed = one([
    for profile in data.aria_api_list.flavor_profiles.items :
    profile if endswith(profile._links.region.href, local.region_id)
  ])
}

output "same_as_generic_listing" {
  value = true

  precondition {
    condition = (
      data.aria_flavor_profile.test.id == local.listed.id &&
      data.aria_flavor_profile.test.name == local.listed.name &&
      data.aria_flavor_profile.test.external_region_id == local.listed.externalRegionId &&
      sort(keys(data.aria_flavor_profile.test.flavor_mappings)) ==
      sort(keys(local.listed.flavorMappings.mapping))
    )
    error_message = "The flavor profile differs from the one of the generic listing"
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.aria_flavor_profile.test", "id"),
					resource.TestCheckResourceAttrSet("data.aria_flavor_profile.test", "name"),
					resource.TestCheckResourceAttrSet("data.aria_flavor_profile.test", "external_region_id"),
					resource.TestMatchResourceAttr(
						"data.aria_flavor_profile.test", "region_id", uuidPattern),
				),
			},
		},
	})
}
