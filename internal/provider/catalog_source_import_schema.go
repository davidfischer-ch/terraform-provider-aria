// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func CatalogSourceImportSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: strings.Join([]string{
			"Catalog source import resource, imports the items of an existing catalog source " +
				"again (the platform re-reads its cloud templates or workflows).",
			"The import runs when the resource is created, and again whenever it is replaced: " +
				"set `triggers`, or use `replace_triggered_by`. Destroying it changes nothing on " +
				"the platform. The catalog source itself is managed elsewhere, for instance by " +
				"`aria_catalog_source`.",
		}, "\n"),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Identifier, the one of the catalog source",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"source_id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the catalog source to import" + IMMUTABLE,
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"triggers": schema.MapAttribute{
				MarkdownDescription: "Values whose change imports the catalog source again (for " +
					"instance the identifier of a cloud template's latest version)" + IMMUTABLE,
				Optional:    true,
				ElementType: types.StringType,
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.RequiresReplace(),
				},
			},
			"wait_imported": schema.BoolAttribute{
				MarkdownDescription: "Wait for the import to be completed " +
					"(up to 15 minutes, checked every 30 seconds, default is true)",
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(true),
			},
			"items_found": schema.Int32Attribute{
				MarkdownDescription: "Number of items found by the import",
				Computed:            true,
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseStateForUnknown(),
				},
			},
			"items_imported": schema.Int32Attribute{
				MarkdownDescription: "Number of items imported",
				Computed:            true,
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}
