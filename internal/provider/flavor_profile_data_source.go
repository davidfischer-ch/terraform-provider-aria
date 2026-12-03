// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &FlavorProfileDataSource{}

func NewFlavorProfileDataSource() datasource.DataSource {
	return &FlavorProfileDataSource{}
}

// FlavorProfileDataSource defines the data source implementation.
type FlavorProfileDataSource struct {
	client *AriaClient
}

func (self *FlavorProfileDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_flavor_profile"
}

func (self *FlavorProfileDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = FlavorProfileDataSourceSchema()
}

func (self *FlavorProfileDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	self.client = GetDataSourceClient(ctx, req, resp)
}

func (self *FlavorProfileDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var profile FlavorProfileDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &profile)...)
	if resp.Diagnostics.HasError() {
		return
	}

	description := profile.String()
	regionId := profile.RegionId.ValueString()

	entries, diags := ReadAPIListAs[FlavorProfileAPIModel](
		self.client,
		description,
		APIListOptions{Path: FLAVOR_PROFILES_PATH, Sort: []string{"name,ASC"}},
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	match, diags := SelectInRegion(
		entries,
		regionId,
		description,
		func(entry FlavorProfileAPIModel) map[string]LinkAPIModel { return entry.Links },
		func(entry FlavorProfileAPIModel) string { return entry.Name },
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	profile.FromAPI(match)

	// Save the flavor profile into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &profile)...)
}
