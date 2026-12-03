// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &APIListDataSource{}

func NewAPIListDataSource() datasource.DataSource {
	return &APIListDataSource{}
}

// APIListDataSource defines the data source implementation.
type APIListDataSource struct {
	client *AriaClient
}

func (self *APIListDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_api_list"
}

func (self *APIListDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = APIListDataSourceSchema()
}

func (self *APIListDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	self.client = GetDataSourceClient(ctx, req, resp)
}

func (self *APIListDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	// Read Terraform configuration data into the model
	var list APIListDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &list)...)
	if resp.Diagnostics.HasError() {
		return
	}

	options, someDiags := list.Options(ctx)
	resp.Diagnostics.Append(someDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, someDiags := ReadAPIList(self.client, list.String(), options)
	resp.Diagnostics.Append(someDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(list.FromResult(ctx, result)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save the listing into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &list)...)
}
