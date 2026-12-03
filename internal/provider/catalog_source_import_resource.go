// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &CatalogSourceImportResource{}

func NewCatalogSourceImportResource() resource.Resource {
	return &CatalogSourceImportResource{}
}

// CatalogSourceImportResource defines the resource implementation.
type CatalogSourceImportResource struct {
	client *AriaClient
}

func (self *CatalogSourceImportResource) Metadata(
	ctx context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_catalog_source_import"
}

func (self *CatalogSourceImportResource) Schema(
	ctx context.Context,
	req resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = CatalogSourceImportSchema()
}

func (self *CatalogSourceImportResource) Configure(
	ctx context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	self.client = GetResourceClient(ctx, req, resp)
}

// Create imports the catalog source: it is posted again, as read from the platform.
func (self *CatalogSourceImportResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	// Read Terraform plan data into the model
	var sourceImport CatalogSourceImportModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &sourceImport)...)
	if resp.Diagnostics.HasError() {
		return
	}

	source := sourceImport.Source()
	resp.Diagnostics.Append(self.read(ctx, &source)...)
	if resp.Diagnostics.HasError() {
		return
	}

	sourceToAPI, diags := source.ToAPI(ctx)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var sourceFromAPI CatalogSourceAPIModel
	_, updateDiags := self.client.UpdateIt(&source, &sourceFromAPI, sourceToAPI, "POST", 201)
	resp.Diagnostics.Append(updateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(source.FromAPI(ctx, sourceFromAPI)...)
	resp.Diagnostics.Append(WaitCatalogSourceImported(ctx, self.client, &source)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save the import into Terraform state
	sourceImport.FromSource(source)
	resp.Diagnostics.Append(resp.State.Set(ctx, &sourceImport)...)
	tflog.Debug(ctx, fmt.Sprintf("Created %s successfully", sourceImport.String()))
}

// Read forgets the import once its catalog source is gone, which plans importing it again.
func (self *CatalogSourceImportResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	// Read Terraform prior state data into the model
	var sourceImport CatalogSourceImportModel
	resp.Diagnostics.Append(req.State.Get(ctx, &sourceImport)...)
	if resp.Diagnostics.HasError() {
		return
	}

	source := sourceImport.Source()
	var sourceFromAPI CatalogSourceAPIModel
	found, _, readDiags := self.client.ReadIt(&source, &sourceFromAPI)
	resp.Diagnostics.Append(readDiags...)
	if !found {
		resp.State.RemoveResource(ctx)
	}
}

// Update only changes wait_imported, which matters for the next import.
func (self *CatalogSourceImportResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var sourceImport CatalogSourceImportModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &sourceImport)...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &sourceImport)...)
	}
}

// Delete leaves the catalog source and its items as they are.
func (self *CatalogSourceImportResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
}

// read refreshes source from the platform, failing when it does not exist.
func (self *CatalogSourceImportResource) read(
	ctx context.Context,
	source *CatalogSourceModel,
) diag.Diagnostics {
	var sourceFromAPI CatalogSourceAPIModel
	found, _, diags := self.client.ReadIt(source, &sourceFromAPI)
	if diags.HasError() {
		return diags
	}
	if !found {
		diags.AddError(
			"Client error",
			fmt.Sprintf("Unable to import %s, no such catalog source.", source.String()))
		return diags
	}
	diags.Append(source.FromAPI(ctx, sourceFromAPI)...)
	return diags
}
