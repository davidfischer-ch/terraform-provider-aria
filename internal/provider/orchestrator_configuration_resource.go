// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &OrchestratorConfigurationResource{}
var _ resource.ResourceWithImportState = &OrchestratorConfigurationResource{}
var _ resource.ResourceWithModifyPlan = &OrchestratorConfigurationResource{}

func NewOrchestratorConfigurationResource() resource.Resource {
	return &OrchestratorConfigurationResource{}
}

// OrchestratorConfigurationResource defines the resource implementation.
type OrchestratorConfigurationResource struct {
	client *AriaClient
}

func (self *OrchestratorConfigurationResource) Metadata(
	ctx context.Context,
	req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_orchestrator_configuration"
}

func (self *OrchestratorConfigurationResource) Schema(
	ctx context.Context,
	req resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = OrchestratorConfigurationSchema()
}

func (self *OrchestratorConfigurationResource) Configure(
	ctx context.Context,
	req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	self.client = GetResourceClient(ctx, req, resp)
}

// ModifyPlan proposes an update when the configured secure strings are not the ones last written.
//
// Write-only secure strings never differ in the plan: mark the attributes an update changes as
// unknown instead.
func (self *OrchestratorConfigurationResource) ModifyPlan(
	ctx context.Context,
	req resource.ModifyPlanRequest,
	resp *resource.ModifyPlanResponse,
) {
	// Nothing to do on create (everything is unknown) and on destroy.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	changed := true

	// A value not known yet (computed from something not yet applied) will change
	if req.Config.Raw.IsFullyKnown() {
		configurationToAPI, diags := self.toAPI(ctx, req.Plan, req.Config)
		resp.Diagnostics.Append(diags...)

		var checksums types.Map
		resp.Diagnostics.Append(
			req.State.GetAttribute(ctx, path.Root("secure_string_checksums"), &checksums)...,
		)
		if resp.Diagnostics.HasError() {
			return
		}

		changed, diags = SecureStringsChanged(
			ctx,
			configurationToAPI.SecureStringChecksums(),
			checksums,
		)
		resp.Diagnostics.Append(diags...)
	}
	if resp.Diagnostics.HasError() || !changed {
		return
	}

	resp.Diagnostics.Append(
		resp.Plan.SetAttribute(
			ctx,
			path.Root("secure_string_checksums"),
			types.MapUnknown(types.StringType),
		)...,
	)
	resp.Diagnostics.Append(
		resp.Plan.SetAttribute(ctx, path.Root("version_id"), types.StringUnknown())...,
	)
	resp.Diagnostics.Append(
		resp.Plan.SetAttribute(ctx, path.Root("saved_at"), types.StringUnknown())...,
	)
}

func (self *OrchestratorConfigurationResource) Create(
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	// Read Terraform plan data into the model
	var configuration OrchestratorConfigurationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &configuration)...)
	if resp.Diagnostics.HasError() {
		return
	}

	configurationToAPI, diags := self.toAPI(ctx, req.Plan, req.Config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var configurationFromAPI OrchestratorConfigurationAPIModel
	response, createDiags := self.client.CreateIt(
		&configuration,
		&configurationFromAPI,
		configurationToAPI,
	)
	resp.Diagnostics.Append(createDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save configuration into Terraform state, even when its audit log cannot be read
	resp.Diagnostics.Append(configuration.FromAPI(ctx, configurationFromAPI, response)...)
	resp.Diagnostics.Append(configuration.setSecureStringChecksums(ctx, configurationToAPI)...)
	configuration.SavedAt = types.StringNull()
	resp.Diagnostics.Append(self.readSavedAt(&configuration)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &configuration)...)
	tflog.Debug(ctx, fmt.Sprintf("Created %s successfully", configuration.String()))
}

func (self *OrchestratorConfigurationResource) Read(
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	// Read Terraform prior state data into the model
	var configuration OrchestratorConfigurationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &configuration)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var configurationFromAPI OrchestratorConfigurationAPIModel
	found, response, someDiags := self.client.ReadIt(&configuration, &configurationFromAPI)
	resp.Diagnostics.Append(someDiags...)
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(configuration.FromAPI(ctx, configurationFromAPI, response)...)

	event, found, auditDiags := self.client.ReadOrchestratorAuditEvent(
		configuration.Id.ValueString(),
		configuration.String(),
	)
	resp.Diagnostics.Append(auditDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Modified outside of Terraform: the secure strings may differ from those last written
	if found && configuration.setSavedAt(event) {
		tflog.Warn(ctx, fmt.Sprintf(
			"%s was modified outside of Terraform (saved at %s by %s)",
			configuration.String(), event.SavedAt(), event.User))
		configuration.SecureStringChecksums = types.MapNull(types.StringType)
	}

	// Save updated configuration into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &configuration)...)
}

func (self *OrchestratorConfigurationResource) Update(
	ctx context.Context,
	req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	// Read Terraform plan data into the model
	var configuration OrchestratorConfigurationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &configuration)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read Terraform state data into the model
	var configurationFromState OrchestratorConfigurationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &configurationFromState)...)
	if resp.Diagnostics.HasError() {
		return
	}

	configurationToAPI, diags := self.toAPI(ctx, req.Plan, req.Config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// No response body from API, only the changeset (version) available in response headers
	path := configuration.UpdatePath()
	response, err := self.client.R(path).
		SetHeader("x-vro-changeset-sha", configurationFromState.VersionId.ValueString()).
		SetBody(configurationToAPI).
		Put(path)
	err = self.client.HandleAPIResponse(response, err, []int{204})
	if err != nil {
		resp.Diagnostics.AddError(
			"Client error",
			fmt.Sprintf("Unable to update %s, got error: %s", configuration.String(), err))
		return
	}

	// Save updated configuration into Terraform state, even when its audit log cannot be read
	resp.Diagnostics.Append(configuration.FromAPI(ctx, configurationToAPI, response)...)
	resp.Diagnostics.Append(configuration.setSecureStringChecksums(ctx, configurationToAPI)...)
	configuration.SavedAt = configurationFromState.SavedAt
	resp.Diagnostics.Append(self.readSavedAt(&configuration)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &configuration)...)
	tflog.Debug(ctx, fmt.Sprintf("Updated %s successfully", configuration.String()))
}

func (self *OrchestratorConfigurationResource) Delete(
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	// Read Terraform prior state data into the model
	var configuration OrchestratorConfigurationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &configuration)...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(self.client.DeleteIt(&configuration)...)
	}
}

func (self *OrchestratorConfigurationResource) ImportState(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// readSavedAt stores the time of the save just made by Terraform, the latest recorded by the
// configuration's audit log, and keeps saved_at as it is when the log holds none.
func (self *OrchestratorConfigurationResource) readSavedAt(
	configuration *OrchestratorConfigurationModel,
) diag.Diagnostics {
	event, found, diags := self.client.ReadOrchestratorAuditEvent(
		configuration.Id.ValueString(),
		configuration.String(),
	)
	if found {
		configuration.SavedAt = types.StringValue(event.SavedAt())
	}
	return diags
}

// toAPI returns the configuration to write.
//
// The plan holds the write-only secure strings as null: take the attributes from the configuration
// and the rest from the plan (defaults, values computed by Terraform).
func (self *OrchestratorConfigurationResource) toAPI(
	ctx context.Context,
	plan tfsdk.Plan,
	config tfsdk.Config,
) (OrchestratorConfigurationAPIModel, diag.Diagnostics) {
	var configuration, fromConfig OrchestratorConfigurationModel
	diags := plan.Get(ctx, &configuration)
	diags.Append(config.Get(ctx, &fromConfig)...)
	if diags.HasError() {
		return OrchestratorConfigurationAPIModel{}, diags
	}
	configuration.Attributes = fromConfig.Attributes
	configurationToAPI, someDiags := configuration.ToAPI(ctx)
	diags.Append(someDiags...)
	return configurationToAPI, diags
}
