// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TerraformVersionsDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Terraform versions data source, the versions the organization offers " +
			"to its Terraform integrations",
		Attributes: map[string]schema.Attribute{
			"items": schema.ListAttribute{
				MarkdownDescription: "Terraform versions, sorted by version. Each entry holds:\n" +
					"- `id`: Identifier\n" +
					"- `version`: Terraform release (e.g. `1.9.8`)\n" +
					"- `description`: Description\n" +
					"- `url`: Download URL of the Terraform binary\n" +
					"- `authentication_type`: Authentication used to download the binary (`NONE` or `BASIC`)\n" +
					"- `sha256_checksum`: SHA256 checksum of the Terraform binary\n" +
					"- `enabled`: Whether the version can be used\n" +
					"- `created_at`: Creation date\n" +
					"- `created_by`: User who created this version\n" +
					"- `updated_at`: Last update date\n" +
					"- `updated_by`: User who last updated this version\n" +
					"- `org_id`: Organization identifier\n",
				Computed: true,
				ElementType: types.ObjectType{AttrTypes: map[string]attr.Type{
					"id":                  types.StringType,
					"version":             types.StringType,
					"description":         types.StringType,
					"url":                 types.StringType,
					"authentication_type": types.StringType,
					"sha256_checksum":     types.StringType,
					"enabled":             types.BoolType,
					"created_at":          types.StringType,
					"created_by":          types.StringType,
					"updated_at":          types.StringType,
					"updated_by":          types.StringType,
					"org_id":              types.StringType,
				}},
			},
		},
	}
}
