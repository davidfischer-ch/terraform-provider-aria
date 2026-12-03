// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// A Secure String embedded inside an Orchestrator Configuration Value.
func OrchestratorConfigurationSecureStringSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		MarkdownDescription: "Secure String",
		Optional:            true,
		Attributes: map[string]schema.Attribute{
			"value": schema.StringAttribute{
				MarkdownDescription: strings.Join([]string{
					"Value (write-only, never stored in the plan or the state).",
					"Changing it updates the configuration, see `secure_string_checksums`.",
				}, "\n"),
				Required:  true,
				Sensitive: true,
				WriteOnly: true,
			},
		},
	}
}

// A Secure String embedded inside a Computed Orchestrator Configuration Value.
func ComputedOrchestratorConfigurationSecureStringSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		MarkdownDescription: "Secure String",
		Computed:            true,
		Attributes: map[string]schema.Attribute{
			"value": schema.StringAttribute{
				MarkdownDescription: "Value, always null: the platform returns it encrypted.",
				Computed:            true,
				Sensitive:           true,
			},
		},
	}
}
