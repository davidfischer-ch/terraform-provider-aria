// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// 0.12.31 is a real release nobody runs anymore, which keeps the test away from the versions an
// organization offers. The description is what the cleanup binary recognizes it by.
const testTerraformVersion = "0.12.31"
const testTerraformVersionSHA256 = "e5eeba803bc7d8d0cae7ef04ba7c3541c0abd8f9e934a5e3297bf738b31c5c6d"

func TestAccTerraformVersionResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing, the URL being derived from the version
			{
				Config: `
resource "aria_terraform_version" "test" {
  version         = "` + testTerraformVersion + `"
  sha256_checksum = "` + testTerraformVersionSHA256 + `"
  description     = "ARIA_PROVIDER_TEST_TERRAFORM_VERSION"
}

// What the platform lists is what was created
data "aria_terraform_versions" "test" {
  depends_on = [aria_terraform_version.test]

  lifecycle {
    postcondition {
      condition = one([
        for version in self.items : version.id if version.version == aria_terraform_version.test.version
      ]) == aria_terraform_version.test.id
      error_message = "The created version is not the one listed"
    }
  }
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("aria_terraform_version.test", "id"),
					resource.TestCheckResourceAttr("aria_terraform_version.test", "version", testTerraformVersion),
					resource.TestCheckResourceAttr("aria_terraform_version.test", "sha256_checksum", testTerraformVersionSHA256),
					resource.TestCheckResourceAttr(
						"aria_terraform_version.test", "url",
						"https://releases.hashicorp.com/terraform/"+testTerraformVersion+
							"/terraform_"+testTerraformVersion+"_linux_amd64.zip"),
					resource.TestCheckResourceAttr("aria_terraform_version.test", "authentication_type", "NONE"),
					resource.TestCheckResourceAttr("aria_terraform_version.test", "enabled", "true"),
					resource.TestCheckResourceAttrSet("aria_terraform_version.test", "created_at"),
					resource.TestCheckResourceAttrSet("aria_terraform_version.test", "org_id"),
				),
			},
			// ImportState testing, by identifier and then by version
			{
				ResourceName:            "aria_terraform_version.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			{
				ResourceName:            "aria_terraform_version.test",
				ImportState:             true,
				ImportStateId:           testTerraformVersion,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			// Update and Read testing, in place
			{
				Config: `
resource "aria_terraform_version" "test" {
  version         = "` + testTerraformVersion + `"
  sha256_checksum = "` + testTerraformVersionSHA256 + `"
  description     = "ARIA_PROVIDER_TEST_TERRAFORM_VERSION_RENAMED"
  enabled         = false
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							"aria_terraform_version.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						"aria_terraform_version.test", "description",
						"ARIA_PROVIDER_TEST_TERRAFORM_VERSION_RENAMED"),
					resource.TestCheckResourceAttr("aria_terraform_version.test", "enabled", "false"),
					resource.TestCheckResourceAttr("aria_terraform_version.test", "version", testTerraformVersion),
				),
			},
			// Nothing to do once applied
			{
				Config: `
resource "aria_terraform_version" "test" {
  version         = "` + testTerraformVersion + `"
  sha256_checksum = "` + testTerraformVersionSHA256 + `"
  description     = "ARIA_PROVIDER_TEST_TERRAFORM_VERSION_RENAMED"
  enabled         = false
}`,
				PlanOnly: true,
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}
