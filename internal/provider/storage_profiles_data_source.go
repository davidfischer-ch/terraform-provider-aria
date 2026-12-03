// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &StorageProfilesDataSource{}

func NewStorageProfilesDataSource() datasource.DataSource {
	return &StorageProfilesDataSource{}
}

// StorageProfilesDataSource defines the data source implementation.
type StorageProfilesDataSource struct {
	client *AriaClient
}

func (self *StorageProfilesDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_storage_profiles"
}

func (self *StorageProfilesDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = StorageProfilesDataSourceSchema()
}

func (self *StorageProfilesDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	self.client = GetDataSourceClient(ctx, req, resp)
}

func (self *StorageProfilesDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var model StorageProfilesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	profiles, diags := ReadAPIListAs[StorageProfileAPIModel](
		self.client,
		model.String(),
		APIListOptions{Path: STORAGE_PROFILES_PATH, Sort: []string{"name,ASC"}},
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if regionId := model.RegionId.ValueString(); len(regionId) > 0 {
		profiles = FilterInRegion(
			profiles,
			regionId,
			func(profile StorageProfileAPIModel) map[string]LinkAPIModel { return profile.Links },
		)
	}

	model.Items = make([]StorageProfileEntryModel, 0, len(profiles))
	for _, profile := range profiles {
		model.Items = append(model.Items, StorageProfileEntryFromAPI(profile))
	}

	// Save the storage profiles into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
