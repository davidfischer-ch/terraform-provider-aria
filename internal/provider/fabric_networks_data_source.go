// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &FabricNetworksDataSource{}

func NewFabricNetworksDataSource() datasource.DataSource {
	return &FabricNetworksDataSource{}
}

// FabricNetworksDataSource defines the data source implementation.
type FabricNetworksDataSource struct {
	client *AriaClient
}

func (self *FabricNetworksDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_fabric_networks"
}

func (self *FabricNetworksDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = FabricNetworksDataSourceSchema()
}

func (self *FabricNetworksDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	self.client = GetDataSourceClient(ctx, req, resp)
}

func (self *FabricNetworksDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var model FabricNetworksDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	description := model.String()

	networks, diags := ReadAPIListAs[FabricNetworkAPIModel](
		self.client,
		description,
		APIListOptions{Path: FABRIC_NETWORKS_PATH, Sort: []string{"name,ASC"}},
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if regionId := model.RegionId.ValueString(); len(regionId) > 0 {
		networks = FilterInRegion(
			networks,
			regionId,
			func(network FabricNetworkAPIModel) map[string]LinkAPIModel { return network.Links },
		)
	}

	if !model.Ids.IsNull() {
		var ids []string
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		networks, diags = SelectFabricNetworksByIds(networks, ids, description)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	model.Items = make([]FabricNetworkEntryModel, 0, len(networks))
	for _, network := range networks {
		model.Items = append(model.Items, FabricNetworkEntryFromAPI(network))
	}

	// Save the fabric networks into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
