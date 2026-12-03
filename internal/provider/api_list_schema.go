// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func APIListDataSourceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Generic listing data source, for the API endpoints no dedicated " +
			"data source covers.\n\n" +
			"It walks every page of a listing and returns all its entries. Two kinds of " +
			"listing are recognized from the response: the ones answering `content` and " +
			"`totalElements` (Aria Automation services), and the ones answering `link` and " +
			"`total` (Orchestrator, `vco/api/...`). The entries are returned as received, in " +
			"`items`.\n\n" +
			"Three kinds of paging follow from the kind and the path: `page`, `size` and `sort` " +
			"for the `content` kind, `$top`, `$skip` and `$orderby` for the `content` kind of " +
			"the IaaS API (`iaas/api/...`), and `startIndex` and `maxResult` for the " +
			"`orchestrator` kind.",
		Attributes: map[string]schema.Attribute{
			"path": schema.StringAttribute{
				MarkdownDescription: "Path of the listing on the platform, for instance " +
					"`/iaas/api/network-profiles`. A scheme or a host is refused",
				Required:   true,
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"query": schema.MapAttribute{
				MarkdownDescription: "Extra query arguments, for instance " +
					"`{ \"$filter\" = [\"name eq 'abc'\"] }`. The ones driving the pagination " +
					"(`page`, `size` and `sort`, `$top`, `$skip` and `$orderby`, or `startIndex` " +
					"and `maxResult`) are handled by the data source and refused here",
				Optional:    true,
				ElementType: types.ListType{ElemType: types.StringType},
			},
			"sort": schema.ListAttribute{
				MarkdownDescription: "Sorting criteria, in the format `property,(asc|desc)`, " +
					"ascending by default. Only meaningful for the `content` kind, sent as " +
					"`$orderby` (`property asc|desc`) to the IaaS API. Sorting makes the walk " +
					"stable, set it whenever the order of `items` matters",
				Optional:    true,
				ElementType: types.StringType,
			},
			"page_size": schema.Int64Attribute{
				MarkdownDescription: "How many entries to request per page (defaults to " +
					"100)",
				Optional:   true,
				Validators: []validator.Int64{int64validator.AtLeast(1)},
			},
			"api_version": schema.StringAttribute{
				MarkdownDescription: "API version to request (the `apiVersion` query argument). " +
					"Defaults to the version the provider uses for the service serving `path`. " +
					"Required for a service the provider does not know, an empty string then " +
					"requests no version",
				Optional: true,
			},
			"kind": schema.StringAttribute{
				MarkdownDescription: "Kind of listing detected from the response: `content` " +
					"or `orchestrator`. The IaaS API serves the `content` kind",
				Computed: true,
			},
			"total": schema.Int64Attribute{
				MarkdownDescription: "How many entries the listing holds, which is how many `items` " +
					"holds, a mismatch with what the API announced fails the read",
				Computed: true,
			},
			"items": schema.DynamicAttribute{
				MarkdownDescription: "The entries, a list of objects shaped like the API " +
					"returned them (`content` entries or Orchestrator `link` entries). Numbers, " +
					"booleans, nested objects and lists are kept as such",
				Computed: true,
			},
		},
	}
}
