// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// These tests read the data sources listing the platform against a fake one, through a real
// Terraform. What they check is the schemas and how the entries are shaped, the platform itself is
// not needed.

func TestAccTerraformVersionsDataSourceAgainstFakeAPI(t *testing.T) {
	startFakePlatform(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `data "aria_terraform_versions" "test" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.aria_terraform_versions.test", "items.#", "2"),
				resource.TestCheckResourceAttr("data.aria_terraform_versions.test", "items.0.id", "tv-1"),
				resource.TestCheckResourceAttr("data.aria_terraform_versions.test", "items.0.version", "1.9.8"),
				resource.TestCheckResourceAttr("data.aria_terraform_versions.test", "items.0.sha256_checksum", "abc123"),
				resource.TestCheckResourceAttr("data.aria_terraform_versions.test", "items.0.enabled", "true"),
				resource.TestCheckResourceAttr("data.aria_terraform_versions.test", "items.0.authentication_type", "NONE"),
				resource.TestMatchResourceAttr(
					"data.aria_terraform_versions.test", "items.0.url",
					regexp.MustCompile(`terraform_1\.9\.8_linux_amd64\.zip$`)),
				resource.TestCheckResourceAttr("data.aria_terraform_versions.test", "items.1.version", "1.10.0"),
				resource.TestCheckResourceAttr("data.aria_terraform_versions.test", "items.1.enabled", "false"),
			),
		}},
	})
}

func TestAccCatalogTypesDataSourceAgainstFakeAPI(t *testing.T) {
	startFakePlatform(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `data "aria_catalog_types" "test" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.aria_catalog_types.test", "items.#", "2"),
				resource.TestCheckResourceAttr("data.aria_catalog_types.test", "items.0.id", "com.vmw.abx.actions"),
				resource.TestCheckResourceAttr("data.aria_catalog_types.test", "items.0.name", "Extensibility actions"),
				resource.TestCheckResourceAttr("data.aria_catalog_types.test", "items.0.base_uri", "http://abx"),
				resource.TestCheckResourceAttr("data.aria_catalog_types.test", "items.1.id", "com.vmw.vro.workflow"),
			),
		}},
	})
}

func TestAccDeploymentResourceTypesDataSourceAgainstFakeAPI(t *testing.T) {
	startFakePlatform(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `data "aria_deployment_resource_types" "test" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.aria_deployment_resource_types.test", "items.#", "2"),
				resource.TestCheckResourceAttr("data.aria_deployment_resource_types.test", "items.0.name", "Cloud.vSphere.Machine"),
				resource.TestCheckResourceAttr("data.aria_deployment_resource_types.test", "items.0.display_name", "Machine"),
				resource.TestCheckResourceAttr("data.aria_deployment_resource_types.test", "items.0.composable", "true"),
				resource.TestCheckResourceAttr("data.aria_deployment_resource_types.test", "items.1.composable", "false"),
			),
		}},
	})
}

func TestAccFlavorProfileDataSourceAgainstFakeAPI(t *testing.T) {
	startFakePlatform(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
data "aria_flavor_profile" "test" {
  region_id = "` + fakeRegionOne + `"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.aria_flavor_profile.test", "id", "fp-1"),
					resource.TestCheckResourceAttr("data.aria_flavor_profile.test", "name", "Region one"),
					resource.TestCheckResourceAttr("data.aria_flavor_profile.test", "flavor_mappings.%", "2"),
					resource.TestCheckResourceAttr("data.aria_flavor_profile.test", "flavor_mappings.RedHat-S.instance_type", "small"),
					resource.TestCheckResourceAttr("data.aria_flavor_profile.test", "flavor_mappings.RedHat-S.cpu_count", "2"),
					resource.TestCheckResourceAttr("data.aria_flavor_profile.test", "flavor_mappings.RedHat-S.memory", "4096"),
					// The instance type is named name by some versions of the API.
					resource.TestCheckResourceAttr("data.aria_flavor_profile.test", "flavor_mappings.Named.instance_type", "named-type"),
					// What the API does not populate is null rather than zero.
					resource.TestCheckNoResourceAttr("data.aria_flavor_profile.test", "flavor_mappings.Named.memory"),
				),
			},
			{
				Config: `
data "aria_flavor_profile" "test" {
  region_id = "` + fakeRegionThree + `"
}`,
				ExpectError: regexp.MustCompile(`found 2 matching of 4 in total, expected exactly 1`),
			},
			{
				Config: `
data "aria_flavor_profile" "test" {
  region_id = "00000000-0000-0000-0000-000000000000"
}`,
				ExpectError: regexp.MustCompile(`found 0 matching of 4 in total, expected exactly 1`),
			},
		},
	})
}

func TestAccFabricNetworksDataSourceAgainstFakeAPI(t *testing.T) {
	startFakePlatform(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `data "aria_fabric_networks" "all" {}`,
				Check: resource.TestCheckResourceAttr(
					"data.aria_fabric_networks.all", "items.#", "3"),
			},
			{
				Config: `
data "aria_fabric_networks" "test" {
  region_id = "` + fakeRegionOne + `"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.#", "2"),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.0.id", "fn-1"),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.0.region_id", fakeRegionOne),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.0.is_default", "true"),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.0.tags.#", "2"),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.0.tags.0.key", "vlan_id"),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.0.tags.0.value", "101"),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.0.custom_properties.dvsUuid", "abc"),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.0.cloud_account_ids.#", "1"),
					// Nothing the API leaves out is null, so that for expressions never trip on it.
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.1.tags.#", "0"),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.1.cloud_account_ids.#", "0"),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.1.custom_properties.%", "0"),
				),
			},
			{
				Config: `
data "aria_fabric_networks" "test" {
  region_id = "` + fakeRegionOne + `"
  ids       = ["fn-2"]
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.#", "1"),
					resource.TestCheckResourceAttr("data.aria_fabric_networks.test", "items.0.id", "fn-2"),
				),
			},
			{
				// Known, but in the other region.
				Config: `
data "aria_fabric_networks" "test" {
  region_id = "` + fakeRegionOne + `"
  ids       = ["fn-2", "fn-3", "fn-unknown"]
}`,
				ExpectError: regexp.MustCompile(`no such fabric network: fn-3, fn-unknown`),
			},
		},
	})
}

func TestAccStorageProfilesDataSourceAgainstFakeAPI(t *testing.T) {
	startFakePlatform(t)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `data "aria_storage_profiles" "all" {}`,
				Check: resource.TestCheckResourceAttr(
					"data.aria_storage_profiles.all", "items.#", "2"),
			},
			{
				Config: `
data "aria_storage_profiles" "test" {
  region_id = "` + fakeRegionOne + `"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.aria_storage_profiles.test", "items.#", "1"),
					resource.TestCheckResourceAttr("data.aria_storage_profiles.test", "items.0.name", "gold"),
					resource.TestCheckResourceAttr("data.aria_storage_profiles.test", "items.0.region_id", fakeRegionOne),
					resource.TestCheckResourceAttr("data.aria_storage_profiles.test", "items.0.default_item", "true"),
					resource.TestCheckResourceAttr("data.aria_storage_profiles.test", "items.0.supports_encryption", "true"),
					resource.TestCheckResourceAttr("data.aria_storage_profiles.test", "items.0.tags.0.key", "tier"),
					resource.TestCheckResourceAttr("data.aria_storage_profiles.test", "items.0.disk_properties.provisioningType", "thin"),
				),
			},
		},
	})
}
