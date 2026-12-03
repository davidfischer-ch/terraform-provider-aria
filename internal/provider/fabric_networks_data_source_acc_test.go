// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccFabricNetworksDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Read testing, all of them then the ones of a region then some of them
			{
				Config: testRegionHCL + `
data "aria_fabric_networks" "all" {}

data "aria_fabric_networks" "region" {
  region_id = local.region_id
}

data "aria_fabric_networks" "some" {
  region_id = local.region_id
  ids       = [data.aria_fabric_networks.region.items[0].id]
}

data "aria_api_list" "all" {
  path      = "/iaas/api/fabric-networks"
  sort      = ["name,ASC"]
  page_size = 20 # Walks several pages
}

output "same_as_generic_listing" {
  value = true

  precondition {
    condition = (
      [for network in data.aria_fabric_networks.all.items : network.id] ==
      [for network in data.aria_api_list.all.items : network.id]
    )
    error_message = "The networks differ from the ones of the generic listing"
  }
}

output "region_scoping" {
  value = true

  precondition {
    condition = (
      length(data.aria_fabric_networks.region.items) > 0 &&
      alltrue([for network in data.aria_fabric_networks.region.items : network.region_id == local.region_id]) &&
      length(data.aria_fabric_networks.region.items) <= length(data.aria_fabric_networks.all.items)
    )
    error_message = "The networks of the region are not the ones defined in it"
  }
}

output "ids_scoping" {
  value = true

  precondition {
    condition = (
      length(data.aria_fabric_networks.some.items) == 1 &&
      data.aria_fabric_networks.some.items[0].id == data.aria_fabric_networks.region.items[0].id
    )
    error_message = "The networks of the identifiers are not the ones asked for"
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr("data.aria_fabric_networks.all", "items.#", nonZeroCount),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.some", "items.#", "1"),
					resource.TestCheckResourceAttrSet("data.aria_fabric_networks.some", "items.0.name"),
					resource.TestCheckResourceAttrSet("data.aria_fabric_networks.some", "items.0.cidr"),
				),
			},
			// An identifier no network has is reported
			{
				Config: `
data "aria_fabric_networks" "test" {
  ids = ["00000000-0000-0000-0000-000000000000"]
}`,
				ExpectError: regexp.MustCompile(`no such fabric network:\s+00000000-0000-0000-0000-000000000000`),
			},
		},
	})
}
