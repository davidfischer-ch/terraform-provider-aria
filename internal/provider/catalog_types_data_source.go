// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &CatalogTypesDataSource{}

func NewCatalogTypesDataSource() datasource.DataSource {
	return &CatalogTypesDataSource{}
}

// CatalogTypesDataSource defines the data source implementation.
type CatalogTypesDataSource struct {
	client *AriaClient
}

func (self *CatalogTypesDataSource) Metadata(
	ctx context.Context,
	req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_catalog_types"
}

func (self *CatalogTypesDataSource) Schema(
	ctx context.Context,
	req datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = CatalogTypesDataSourceSchema()
}

func (self *CatalogTypesDataSource) Configure(
	ctx context.Context,
	req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	self.client = GetDataSourceClient(ctx, req, resp)
}

func (self *CatalogTypesDataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var model CatalogTypesDataSourceModel

	entries, diags := ReadAPIListAs[CatalogTypeAPIModel](
		self.client,
		"Catalog types",
		APIListOptions{Path: "catalog/api/types", Sort: []string{"name,ASC"}},
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Items = make([]CatalogTypeEntryModel, 0, len(entries))
	for _, entry := range entries {
		model.Items = append(model.Items, CatalogTypeEntryFromAPI(entry))
	}

	// Save the catalog types into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
