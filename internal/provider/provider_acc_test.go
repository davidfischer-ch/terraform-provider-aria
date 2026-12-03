// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// testAccProtoV6ProviderFactories are used to instantiate a provider during
// acceptance testing. The factory function will be invoked for every Terraform
// CLI command executed to create a provider server to which the CLI can
// reattach.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"aria": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccPreCheck(t *testing.T) {
	// You can add code here to run prior to any test case execution, for example assertions
	// about the appropriate environment variables being set are common to see in a pre-check
	// function.
}

// An identifier, the way the platform writes them.
var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// A count greater than zero.
var nonZeroCount = regexp.MustCompile(`^[1-9][0-9]*$`)

// The region the region scoped tests run against: one holding a single flavor profile, which is
// what the data source requires. It is derived from the platform, no fixture is needed.
const testRegionHCL = `
data "aria_api_list" "flavor_profiles" {
  path = "/iaas/api/flavor-profiles"
  sort = ["name,ASC"]
}

locals {
  flavor_profile_regions = [
    for profile in data.aria_api_list.flavor_profiles.items :
    element(split("/", profile._links.region.href), -1)
  ]
  region_id = [
    for region in distinct(local.flavor_profile_regions) :
    region if length([for other in local.flavor_profile_regions : other if other == region]) == 1
  ][0]
}
`
