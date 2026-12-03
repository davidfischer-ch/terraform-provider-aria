// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &DeploymentResourceTypesDataSource{}

func NewDeploymentResourceTypesDataSource() datasource.DataSource {
	return &DeploymentResourceTypesDataSource{}
}

// DeploymentResourceTypesDataSource defines the data source implementation.
type DeploymentResourceTypesDataSource struct {
	client *AriaClient
}

func (self *DeploymentResourceTypesDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_deployment_resource_types"
}

func (self *DeploymentResourceTypesDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = DeploymentResourceTypesDataSourceSchema()
}

func (self *DeploymentResourceTypesDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	self.client = GetDataSourceClient(ctx, req, resp)
}

func (self *DeploymentResourceTypesDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var model DeploymentResourceTypesDataSourceModel

	entries, diags := ReadAPIListAs[DeploymentResourceTypeAPIModel](
		self.client,
		"Deployment resource types",
		APIListOptions{Path: "deployment/api/resource-types", Sort: []string{"name,ASC"}},
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Items = make([]DeploymentResourceTypeEntryModel, 0, len(entries))
	for _, entry := range entries {
		model.Items = append(model.Items, DeploymentResourceTypeEntryFromAPI(entry))
	}

	// Save the deployment resource types into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
