// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func CatalogTypesDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Catalog types data source, every type of catalog item",
		Attributes: map[string]schema.Attribute{
			"items": schema.ListAttribute{
				MarkdownDescription: "Catalog types, sorted by name. Each entry holds:\n" +
					"- `id`: Identifier (e.g. `com.vmw.vro.workflow`)\n" +
					"- `name`: Name\n" +
					"- `base_uri`: Base URI of the service serving the type\n" +
					"- `created_at`: Creation date\n" +
					"- `created_by`: User who created this type\n" +
					"- `icon_id`: Identifier of the icon of the type\n",
				Computed: true,
				ElementType: types.ObjectType{AttrTypes: map[string]attr.Type{
					"id":         types.StringType,
					"name":       types.StringType,
					"base_uri":   types.StringType,
					"created_at": types.StringType,
					"created_by": types.StringType,
					"icon_id":    types.StringType,
				}},
			},
		},
	}
}
