// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The type of the tags the data sources list.
var tagEntryType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"key":   types.StringType,
	"value": types.StringType,
}}

func FabricNetworksDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Fabric networks data source, the networks discovered on the cloud " +
			"accounts. The listing is sorted by name",
		Attributes: map[string]schema.Attribute{
			"region_id": schema.StringAttribute{
				MarkdownDescription: "Only the networks defined in this region",
				Optional:            true,
			},
			"ids": schema.SetAttribute{
				MarkdownDescription: "Only the networks having one of these identifiers (for " +
					"instance the `fabric_network_ids` of a network profile). It is an error " +
					"for an identifier to match no network, once `region_id` is applied",
				Optional:    true,
				ElementType: types.StringType,
			},
			"items": schema.ListAttribute{
				MarkdownDescription: "Fabric networks. Each entry holds:\n" +
					"- `id`: Identifier\n" +
					"- `name`: Name\n" +
					"- `description`: Description\n" +
					"- `external_id`: Identifier on the cloud account side\n" +
					"- `external_region_id`: Identifier of the region on the cloud account side\n" +
					"- `region_id`: Identifier of the region the network is defined in\n" +
					"- `cidr`: CIDR\n" +
					"- `ipv6_cidr`: IPv6 CIDR\n" +
					"- `is_public`: Whether the network supports public IP assignment\n" +
					"- `is_default`: Whether this is the default network of the zone\n" +
					"- `zone_id`: Availability zone the network is defined for\n" +
					"- `network_domain_id`: Identifier of the network domain holding the network\n" +
					"- `cloud_account_ids`: Identifiers of the cloud accounts the network belongs to\n" +
					"- `tags`: Tags set on the network, in the order the API returns them (`key` and `value`)\n" +
					"- `custom_properties`: Custom properties\n" +
					"- `owner`: Owner\n" +
					"- `org_id`: Organization identifier\n" +
					"- `created_at`: Creation date\n" +
					"- `updated_at`: Last update date\n",
				Computed: true,
				ElementType: types.ObjectType{AttrTypes: map[string]attr.Type{
					"id":                 types.StringType,
					"name":               types.StringType,
					"description":        types.StringType,
					"external_id":        types.StringType,
					"external_region_id": types.StringType,
					"region_id":          types.StringType,
					"cidr":               types.StringType,
					"ipv6_cidr":          types.StringType,
					"is_public":          types.BoolType,
					"is_default":         types.BoolType,
					"zone_id":            types.StringType,
					"network_domain_id":  types.StringType,
					"cloud_account_ids":  types.ListType{ElemType: types.StringType},
					"tags":               types.ListType{ElemType: tagEntryType},
					"custom_properties":  types.MapType{ElemType: types.StringType},
					"owner":              types.StringType,
					"org_id":             types.StringType,
					"created_at":         types.StringType,
					"updated_at":         types.StringType,
				}},
			},
		},
	}
}
