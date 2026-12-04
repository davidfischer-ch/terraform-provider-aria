// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"strings"

	dataschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func OrchestratorConfigurationSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: strings.Join([]string{
			"Orchestrator configuration resource",
			"The platform never discloses a secure string, and Terraform does not store it " +
				"either (write-only attribute, requires Terraform 1.11 or later).",
			"The provider detects a changed secure string through `secure_string_checksums`: the " +
				"next plan proposes to overwrite the configuration with yours.",
			"A configuration modified outside of Terraform, as in the Orchestrator client, is " +
				"overwritten on the next apply: its audit log records a save later than " +
				"`saved_at`, or its `version` differs from yours.",
			"The audit log is optional: without access to it (absent or forbidden), only the " +
				"`version` is compared, and a save keeping the version goes unnoticed.",
		}, "\n"),
		Attributes: map[string]schema.Attribute{
			"id": ComputedIdentifierSchema(""),
			"name": schema.StringAttribute{
				MarkdownDescription: "Configuration name",
				Required:            true,
			},
			"description": RequiredDescriptionSchema(),
			"category_id": schema.StringAttribute{
				MarkdownDescription: "Where to store the configuration (Category's identifier)",
				Required:            true,
			},
			"version": schema.StringAttribute{
				MarkdownDescription: "Configuration version (e.g. 1.0.0)",
				Required:            true,
			},
			"version_id": schema.StringAttribute{
				MarkdownDescription: "Configuration's latest changeset identifier",
				Computed:            true,
			},
			"attributes": schema.ListNestedAttribute{
				MarkdownDescription: "Attributes to store",
				Required:            true,
				NestedObject:        OrchestratorConfigurationAttributeSchema(),
			},
			"force_delete": schema.BoolAttribute{
				MarkdownDescription: "Force destroying the configuration (bypass references check).",
				Computed:            true,
				Optional:            true,
				Default:             booldefault.StaticBool(false),
			},
			"secure_string_checksums": schema.MapAttribute{
				MarkdownDescription: strings.Join([]string{
					"SHA-256 of each secure string last written by Terraform, managed by the " +
						"provider. Keyed by attribute name, followed by the element's index for " +
						"an array's element (e.g. `passwords[1]`).",
					"A different checksum, or none (resource imported, or modified outside of " +
						"Terraform) plans an update of the configuration.",
					"Beware that the checksum of a short or guessable value can be brute-forced.",
				}, "\n"),
				ElementType: types.StringType,
				Computed:    true,
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.UseNonNullStateForUnknown(),
				},
			},
			"saved_at": schema.StringAttribute{
				MarkdownDescription: strings.Join([]string{
					"Time of the configuration's latest save recorded by the Orchestrator audit " +
						"log (RFC 3339, UTC, e.g. `2026-01-31T12:00:00.000Z`).",
					"A later save means the configuration was modified outside of Terraform: " +
						"`secure_string_checksums` is dropped and the next plan proposes to " +
						"overwrite it.",
					"It stays null, or keeps its value, without access to the audit log (absent " +
						"or forbidden).",
				}, "\n"),
				Computed: true,
			},
		},
	}
}

func OrchestratorConfigurationDataSourceSchema() dataschema.Schema {
	return dataschema.Schema{
		MarkdownDescription: "Orchestrator configuration resource",
		Attributes: map[string]dataschema.Attribute{
			"id": RequiredIdentifierSchema(""),
			"name": schema.StringAttribute{
				MarkdownDescription: "Configuration name",
				Computed:            true,
			},
			"description": ComputedDescriptionSchema(),
			"category_id": schema.StringAttribute{
				MarkdownDescription: "Where to store the configuration (Category's identifier)",
				Computed:            true,
			},
			"version": schema.StringAttribute{
				MarkdownDescription: "Configuration version (e.g. 1.0.0)",
				Computed:            true,
			},
			"version_id": schema.StringAttribute{
				MarkdownDescription: "Configuration's latest changeset identifier",
				Computed:            true,
			},
			"attributes": schema.ListNestedAttribute{
				MarkdownDescription: "Attributes to store",
				Computed:            true,
				NestedObject:        ComputedOrchestratorConfigurationAttributeSchema(),
			},
		},
	}
}
