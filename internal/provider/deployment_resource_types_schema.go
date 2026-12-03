// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func DeploymentResourceTypesDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Deployment resource types data source, every type of resource a " +
			"deployment can hold",
		Attributes: map[string]schema.Attribute{
			"items": schema.ListAttribute{
				MarkdownDescription: "Deployment resource types, sorted by name. Each entry holds:\n" +
					"- `id`: Identifier\n" +
					"- `name`: Resource type name (e.g. `Cloud.vSphere.Machine`)\n" +
					"- `display_name`: Display name\n" +
					"- `description`: Description\n" +
					"- `provider_id`: Identifier of the provider of the resource type\n" +
					"- `account_type`: Account type the resource type belongs to\n" +
					"- `composable`: Whether the resource type can be composed with other types\n" +
					"- `org_id`: Organization identifier\n" +
					"- `project_id`: Project identifier, when scoped to one\n" +
					"- `created_at`: Creation date\n" +
					"- `created_by`: User who created this resource type\n" +
					"- `updated_at`: Last update date\n" +
					"- `updated_by`: User who last updated this resource type\n",
				Computed: true,
				ElementType: types.ObjectType{AttrTypes: map[string]attr.Type{
					"id":           types.StringType,
					"name":         types.StringType,
					"display_name": types.StringType,
					"description":  types.StringType,
					"provider_id":  types.StringType,
					"account_type": types.StringType,
					"composable":   types.BoolType,
					"org_id":       types.StringType,
					"project_id":   types.StringType,
					"created_at":   types.StringType,
					"created_by":   types.StringType,
					"updated_at":   types.StringType,
					"updated_by":   types.StringType,
				}},
			},
		},
	}
}
