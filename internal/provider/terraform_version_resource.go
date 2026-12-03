// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &TerraformVersionResource{}
var _ resource.ResourceWithImportState = &TerraformVersionResource{}
var _ resource.ResourceWithModifyPlan = &TerraformVersionResource{}

func NewTerraformVersionResource() resource.Resource {
	return &TerraformVersionResource{}
}

// TerraformVersionResource defines the resource implementation.
type TerraformVersionResource struct {
	client *AriaClient
}

func (self *TerraformVersionResource) Metadata(
	ctx context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_terraform_version"
}

func (self *TerraformVersionResource) Schema(
	ctx context.Context,
	req resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = TerraformVersionSchema()
}

func (self *TerraformVersionResource) Configure(
	ctx context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	self.client = GetResourceClient(ctx, req, resp)
}

// ModifyPlan proposes an update when the configured password is not the one last written.
//
// The password is write-only and never differs in the plan: mark the attributes an update changes
// as unknown instead.
func (self *TerraformVersionResource) ModifyPlan(
	ctx context.Context,
	req resource.ModifyPlanRequest,
	resp *resource.ModifyPlanResponse,
) {
	// Nothing to do on create (everything is unknown) and on destroy.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var password, checksum types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password"), &password)...)
	resp.Diagnostics.Append(
		req.State.GetAttribute(ctx, path.Root("password_checksum"), &checksum)...,
	)
	if resp.Diagnostics.HasError() || !TerraformVersionPasswordChanged(password, checksum) {
		return
	}

	for _, name := range []string{"password_checksum", "updated_at", "updated_by"} {
		resp.Diagnostics.Append(
			resp.Plan.SetAttribute(ctx, path.Root(name), types.StringUnknown())...,
		)
	}
}

func (self *TerraformVersionResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	// Read Terraform plan data into the model
	var version TerraformVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &version)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The password is write-only, it is only available from the configuration
	var password types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password"), &password)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var versionFromAPI TerraformVersionAPIModel
	_, createDiags := self.client.CreateIt(&version, &versionFromAPI, version.ToAPI(password))
	resp.Diagnostics.Append(createDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save Terraform version into Terraform state
	version.FromAPI(versionFromAPI)
	version.SetPasswordChecksum(password)
	resp.Diagnostics.Append(resp.State.Set(ctx, &version)...)
	tflog.Debug(ctx, fmt.Sprintf("Created %s successfully", version.String()))
}

func (self *TerraformVersionResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	// Read Terraform prior state data into the model
	var version TerraformVersionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &version)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var versionFromAPI TerraformVersionAPIModel
	found, _, readDiags := self.client.ReadIt(&version, &versionFromAPI)
	resp.Diagnostics.Append(readDiags...)
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	if resp.Diagnostics.HasError() {
		return
	}

	// Modified outside of Terraform: drop the checksum, which makes the next plan write the
	// configured password again.
	if SecretModifiedOutside(version.UpdatedAt, versionFromAPI.UpdatedAt) {
		tflog.Warn(ctx, fmt.Sprintf(
			"%s was modified outside of Terraform (updated_at %s, expected %s)",
			version.String(), versionFromAPI.UpdatedAt, version.UpdatedAt.ValueString()))
		version.PasswordChecksum = types.StringNull()
	}

	// Save updated Terraform version into Terraform state
	version.FromAPI(versionFromAPI)
	resp.Diagnostics.Append(resp.State.Set(ctx, &version)...)
}

func (self *TerraformVersionResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	// Read Terraform plan data into the model
	var version TerraformVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &version)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The password is write-only, it is only available from the configuration
	var password types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password"), &password)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var versionFromAPI TerraformVersionAPIModel
	_, updateDiags := self.client.UpdateIt(
		&version,
		&versionFromAPI,
		version.ToAPI(password),
		"PATCH",
	)
	resp.Diagnostics.Append(updateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save updated Terraform version into Terraform state
	version.FromAPI(versionFromAPI)
	version.SetPasswordChecksum(password)
	resp.Diagnostics.Append(resp.State.Set(ctx, &version)...)
	tflog.Debug(ctx, fmt.Sprintf("Updated %s successfully", version.String()))
}

func (self *TerraformVersionResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	// Read Terraform prior state data into the model
	var version TerraformVersionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &version)...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(self.client.DeleteIt(&version)...)
	}
}

// Import a version by its identifier or by the version of Terraform it stands for (e.g. 1.9.8),
// the latter being what a configuration knows about it.
func (self *TerraformVersionResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	description := fmt.Sprintf("Terraform Version %s", req.ID)

	entries, diags := ReadAPIListAs[TerraformVersionAPIModel](
		self.client,
		description,
		APIListOptions{Path: TERRAFORM_VERSIONS_PATH, Sort: []string{"version,ASC"}},
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	matches := slices.DeleteFunc(slices.Clone(entries), func(entry TerraformVersionAPIModel) bool {
		return entry.Id != req.ID && entry.Version != req.ID
	})
	if len(matches) != 1 {
		known := make([]string, 0, len(entries))
		for _, entry := range entries {
			known = append(known, fmt.Sprintf("%s (%s)", entry.Version, entry.Id))
		}
		resp.Diagnostics.AddError(
			"Client error",
			fmt.Sprintf(
				"Unable to import %s, %d matches by identifier or version, expected 1. "+
					"Import by identifier to distinguish versions of the same release, among: %s.",
				description, len(matches), strings.Join(known, ", ")))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), matches[0].Id)...)
}
