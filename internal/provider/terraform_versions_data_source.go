// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &TerraformVersionsDataSource{}

func NewTerraformVersionsDataSource() datasource.DataSource {
	return &TerraformVersionsDataSource{}
}

// TerraformVersionsDataSource defines the data source implementation.
type TerraformVersionsDataSource struct {
	client *AriaClient
}

func (self *TerraformVersionsDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_terraform_versions"
}

func (self *TerraformVersionsDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = TerraformVersionsDataSourceSchema()
}

func (self *TerraformVersionsDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	self.client = GetDataSourceClient(ctx, req, resp)
}

func (self *TerraformVersionsDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var model TerraformVersionsDataSourceModel

	entries, diags := ReadAPIListAs[TerraformVersionAPIModel](
		self.client,
		"Terraform versions",
		APIListOptions{Path: TERRAFORM_VERSIONS_PATH, Sort: []string{"version,ASC"}},
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Items = make([]TerraformVersionEntryModel, 0, len(entries))
	for _, entry := range entries {
		model.Items = append(model.Items, TerraformVersionEntryFromAPI(entry))
	}

	// Save the Terraform versions into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
