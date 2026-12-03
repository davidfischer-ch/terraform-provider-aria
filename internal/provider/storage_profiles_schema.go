// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func StorageProfilesDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Storage profiles data source. The listing is sorted by name",
		Attributes: map[string]schema.Attribute{
			"region_id": schema.StringAttribute{
				MarkdownDescription: "Only the profiles defined for this region",
				Optional:            true,
			},
			"items": schema.ListAttribute{
				MarkdownDescription: "Storage profiles. Each entry holds:\n" +
					"- `id`: Identifier\n" +
					"- `name`: Name\n" +
					"- `description`: Description\n" +
					"- `default_item`: Whether this is the default profile of the region\n" +
					"- `supports_encryption`: Whether the profile supports encryption\n" +
					"- `external_region_id`: Identifier of the region on the cloud account side\n" +
					"- `region_id`: Identifier of the region the profile is defined for\n" +
					"- `cloud_account_id`: Identifier of the cloud account the profile belongs to\n" +
					"- `tags`: Tags representing the capabilities of the storage (`key` and `value`)\n" +
					"- `disk_properties`: Properties applied on the disks provisioned from the profile\n" +
					"- `owner`: Owner\n" +
					"- `org_id`: Organization identifier\n" +
					"- `created_at`: Creation date\n" +
					"- `updated_at`: Last update date\n",
				Computed: true,
				ElementType: types.ObjectType{AttrTypes: map[string]attr.Type{
					"id":                  types.StringType,
					"name":                types.StringType,
					"description":         types.StringType,
					"default_item":        types.BoolType,
					"supports_encryption": types.BoolType,
					"external_region_id":  types.StringType,
					"region_id":           types.StringType,
					"cloud_account_id":    types.StringType,
					"tags":                types.ListType{ElemType: tagEntryType},
					"disk_properties":     types.MapType{ElemType: types.StringType},
					"owner":               types.StringType,
					"org_id":              types.StringType,
					"created_at":          types.StringType,
					"updated_at":          types.StringType,
				}},
			},
		},
	}
}
