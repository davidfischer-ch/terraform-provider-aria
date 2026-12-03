// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func testAccOrchestratorConfigurationSecureStringConfig(
	description string,
	password string,
	tokens ...string,
) string {
	elements := ""
	for _, token := range tokens {
		elements += fmt.Sprintf("{ secure_string = { value = %q } },\n", token)
	}
	return fmt.Sprintf(`
resource "aria_orchestrator_category" "root" {
  name      = "ARIA_PROVIDER_TEST_SECURE"
  type      = "ConfigurationElementCategory"
  parent_id = ""
}

resource "aria_orchestrator_configuration" "test" {
  name        = "ARIA_PROVIDER_TEST_CONFIG_SECURE"
  description = %q
  category_id = aria_orchestrator_category.root.id
  version     = "1.0.0"

  attributes = [
    {
      name        = "url"
      description = "Some string value"
      type        = "string"
      value = {
        string = {
          value = "https://example.org"
        }
      }
    },
    {
      name        = "password"
      description = "Some secure string value"
      type        = "SecureString"
      value = {
        secure_string = {
          value = %q
        }
      }
    },
    {
      name        = "tokens"
      description = "Some array of secure string values"
      type        = "Array/SecureString"
      value = {
        array = {
          elements = [
            %s
          ]
        }
      }
    }
  ]

  force_delete = true
}
`, description, password, elements)
}

func TestAccOrchestratorConfigurationResourceSecureString(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// Write-only attributes need Terraform 1.11 or later
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_11_0),
		},
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccOrchestratorConfigurationSecureStringConfig("Secure.", "p", "a", "b"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("aria_orchestrator_configuration.test", "id"),
					// Write-only: never stored, only its checksum is
					resource.TestCheckNoResourceAttr(
						"aria_orchestrator_configuration.test",
						"attributes.1.value.secure_string.value",
					),
					resource.TestCheckResourceAttr(
						"aria_orchestrator_configuration.test",
						"secure_string_checksums.password",
						SecretValueChecksum("p"),
					),
					resource.TestCheckResourceAttr(
						"aria_orchestrator_configuration.test",
						"secure_string_checksums.tokens[1]",
						SecretValueChecksum("b"),
					),
				),
			},
			// No-op testing (neither the platform's encrypted values nor its changeset drift us)
			{
				Config: testAccOrchestratorConfigurationSecureStringConfig("Secure.", "p", "a", "b"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			// Update a secure string inside an array, the plan must propose it
			{
				Config: testAccOrchestratorConfigurationSecureStringConfig("Secure.", "p", "a", "c"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							"aria_orchestrator_configuration.test",
							plancheck.ResourceActionUpdate,
						),
					},
				},
				Check: resource.TestCheckResourceAttr(
					"aria_orchestrator_configuration.test",
					"secure_string_checksums.tokens[1]",
					SecretValueChecksum("c"),
				),
			},
			// No-op testing after an update
			{
				Config: testAccOrchestratorConfigurationSecureStringConfig("Secure.", "p", "a", "c"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			// Update a secure string outside of an array, the plan must propose it
			{
				Config: testAccOrchestratorConfigurationSecureStringConfig("Secure.", "q", "a", "c"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							"aria_orchestrator_configuration.test",
							plancheck.ResourceActionUpdate,
						),
					},
				},
				Check: resource.TestCheckResourceAttr(
					"aria_orchestrator_configuration.test",
					"secure_string_checksums.password",
					SecretValueChecksum("q"),
				),
			},
			// Update the description, the secure strings are written again, unchanged
			{
				Config: testAccOrchestratorConfigurationSecureStringConfig("Updated.", "q", "a", "c"),
				Check: resource.TestCheckResourceAttr(
					"aria_orchestrator_configuration.test",
					"secure_string_checksums.password",
					SecretValueChecksum("q"),
				),
			},
			// ImportState testing, the secure strings (and their checksums) cannot be known
			{
				ResourceName:            "aria_orchestrator_configuration.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_delete", "secure_string_checksums"},
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}
