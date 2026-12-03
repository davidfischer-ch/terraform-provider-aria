// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func FlavorProfileDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Flavor profile data source, the profile of a region. " +
			"Fails unless the region has exactly one",
		Attributes: map[string]schema.Attribute{
			"region_id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the region the profile is defined for",
				Required:            true,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Identifier",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name",
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description",
				Computed:            true,
			},
			"external_region_id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the region on the cloud account side",
				Computed:            true,
			},
			"cloud_account_id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the cloud account the profile belongs to",
				Computed:            true,
			},
			"owner": schema.StringAttribute{
				MarkdownDescription: "Owner",
				Computed:            true,
			},
			"org_id": schema.StringAttribute{
				MarkdownDescription: "Organization identifier",
				Computed:            true,
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Creation date",
				Computed:            true,
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "Last update date",
				Computed:            true,
			},
			"flavor_mappings": schema.MapAttribute{
				MarkdownDescription: "Flavors of the profile, by name. Each flavor holds:\n" +
					"- `instance_type`: Instance type on the cloud account side\n" +
					"- `cpu_count`: Number of CPU cores, null when inapplicable\n" +
					"- `memory`: Memory in megabytes, null when inapplicable\n" +
					"- `storage_type`: Type of storage the instance type supports\n" +
					"- `network_type`: Type of network the instance type supports\n" +
					"- `boot_disk_size`: Size of the boot disk in megabytes, null when inapplicable\n" +
					"- `data_disk_size`: Size of the data disks in megabytes, null when inapplicable\n" +
					"- `data_disk_max_count`: Number of data disks, null when inapplicable\n",
				Computed: true,
				ElementType: types.ObjectType{AttrTypes: map[string]attr.Type{
					"instance_type":       types.StringType,
					"cpu_count":           types.Int64Type,
					"memory":              types.Int64Type,
					"storage_type":        types.StringType,
					"network_type":        types.StringType,
					"boot_disk_size":      types.Int64Type,
					"data_disk_size":      types.Int64Type,
					"data_disk_max_count": types.Int64Type,
				}},
			},
		},
	}
}
