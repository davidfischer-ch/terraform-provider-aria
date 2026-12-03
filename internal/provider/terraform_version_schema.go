// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

func TerraformVersionSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Terraform version resource, a version of Terraform the " +
			"organization offers to its Terraform integrations",
		Attributes: map[string]schema.Attribute{
			"id": ComputedIdentifierSchema(""),
			"version": schema.StringAttribute{
				MarkdownDescription: "Terraform release (e.g. `1.9.8`)" + IMMUTABLE,
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"sha256_checksum": schema.StringAttribute{
				MarkdownDescription: "SHA256 checksum of the Terraform binary",
				Required:            true,
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "Download URL of the Terraform binary. Defaults to the Linux " +
					"amd64 release served by `releases.hashicorp.com`",
				Optional:   true,
				Computed:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description. Defaults to `Terraform version <version>`",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"authentication_type": schema.StringAttribute{
				MarkdownDescription: "Authentication used to download the binary (`NONE` or " +
					"`BASIC`, defaults to `NONE`)",
				Optional:   true,
				Computed:   true,
				Default:    stringdefault.StaticString("NONE"),
				Validators: []validator.String{stringvalidator.OneOf("NONE", "BASIC")},
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "User name of the `BASIC` authentication",
				Optional:            true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: strings.Join([]string{
					"Password of the `BASIC` authentication (write-only, never stored in the plan " +
						"or the state, requires Terraform 1.11 or later).",
					"Changing it updates the version, see `password_checksum`.",
				}, "\n"),
				Optional:  true,
				Sensitive: true,
				WriteOnly: true,
			},
			"password_checksum": schema.StringAttribute{
				MarkdownDescription: strings.Join([]string{
					"SHA-256 of the `password` last written by Terraform, managed by the provider.",
					"A different checksum, or none for a configured password (resource imported), " +
						"plans an update of the version.",
					"Beware that the checksum of a short or guessable value can be brute-forced.",
				}, "\n"),
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseNonNullStateForUnknown(),
				},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the version can be used (defaults to `true`)",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Creation date",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_by": schema.StringAttribute{
				MarkdownDescription: "User who created this version",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "Last update date",
				Computed:            true,
			},
			"updated_by": schema.StringAttribute{
				MarkdownDescription: "User who last updated this version",
				Computed:            true,
			},
			"org_id": schema.StringAttribute{
				MarkdownDescription: "Organization identifier",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}
