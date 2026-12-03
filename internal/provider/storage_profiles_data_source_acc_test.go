// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccStorageProfilesDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Read testing, all of them then the ones of a region
			{
				Config: testRegionHCL + `
data "aria_storage_profiles" "all" {}

data "aria_storage_profiles" "region" {
  region_id = local.region_id
}

data "aria_api_list" "all" {
  path = "/iaas/api/storage-profiles"
  sort = ["name,ASC"]
}

output "same_as_generic_listing" {
  value = true

  precondition {
    condition = (
      [for profile in data.aria_storage_profiles.all.items : profile.id] ==
      [for profile in data.aria_api_list.all.items : profile.id]
    )
    error_message = "The profiles differ from the ones of the generic listing"
  }
}

output "region_scoping" {
  value = true

  precondition {
    condition = (
      alltrue([for profile in data.aria_storage_profiles.region.items : profile.region_id == local.region_id]) &&
      length(data.aria_storage_profiles.region.items) <= length(data.aria_storage_profiles.all.items)
    )
    error_message = "The profiles of the region are not the ones defined for it"
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"data.aria_storage_profiles.all", "items.#",
						"data.aria_api_list.all", "total",
					),
				),
			},
		},
	})
}
