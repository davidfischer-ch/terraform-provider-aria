// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// OrchestratorConfigurationModel describes the resource data model.
type OrchestratorConfigurationDataSourceModel struct {
	Id          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	CategoryId  types.String `tfsdk:"category_id"`
	Version     types.String `tfsdk:"version"`
	VersionId   types.String `tfsdk:"version_id"`

	// Of type OrchestratrorConfigurationAttributeModel
	Attributes types.List `tfsdk:"attributes"`
}

// OrchestratorConfigurationModel describes the resource data model.
type OrchestratorConfigurationModel struct {
	OrchestratorConfigurationDataSourceModel

	ForceDelete types.Bool `tfsdk:"force_delete"`

	// Of type String
	SecureStringChecksums types.Map `tfsdk:"secure_string_checksums"`

	SavedAt types.String `tfsdk:"saved_at"`
}

// OrchestratorConfigurationAPIModel describes the resource API model.
type OrchestratorConfigurationAPIModel struct {
	Id          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CategoryId  string `json:"category-id"`
	Version     string `json:"version"`

	Attributes []OrchestratorConfigurationAttributeAPIModel `json:"attributes"`
}

func (self OrchestratorConfigurationDataSourceModel) String() string {
	return fmt.Sprintf(
		"Orchestrator Configuration %s (%s)",
		self.Id.ValueString(),
		self.Name.ValueString())
}

// Return an appropriate key that can be used for naming mutexes.
// Create: Identifier can be used to prevent concurrent creation of vRO configurations.
// Read Update Delete: Identifier can be used to prevent concurrent modifications on the instance.
func (self OrchestratorConfigurationDataSourceModel) LockKey() string {
	return "orchestrator-configuration-" + self.Id.ValueString()
}

func (self OrchestratorConfigurationModel) CreatePath() string {
	return "vco/api/configurations"
}

func (self OrchestratorConfigurationDataSourceModel) ReadPath() string {
	return "vco/api/configurations/" + self.Id.ValueString()
}

func (self OrchestratorConfigurationModel) UpdatePath() string {
	return self.ReadPath()
}

func (self OrchestratorConfigurationModel) DeletePath() string {
	path := self.ReadPath()
	if self.ForceDelete.ValueBool() {
		return path + "?force=true"
	}
	return path
}

func (self *OrchestratorConfigurationDataSourceModel) FromAPI(
	ctx context.Context,
	raw OrchestratorConfigurationAPIModel,
	response *resty.Response,
) diag.Diagnostics {
	self.Id = types.StringValue(raw.Id)
	self.Name = types.StringValue(raw.Name)
	self.Description = types.StringValue(raw.Description)
	self.CategoryId = types.StringValue(raw.CategoryId)
	self.Version = types.StringValue(raw.Version)
	self.VersionId = types.StringValue(response.Header().Get("x-vro-changeset-sha"))

	diags := diag.Diagnostics{}

	// Convert attributes from raw
	attributes := []OrchestratorConfigurationAttributeModel{}
	for _, attributeRaw := range raw.Attributes {
		attribute := OrchestratorConfigurationAttributeModel{}
		diags.Append(attribute.FromAPI(ctx, attributeRaw)...)
		attributes = append(attributes, attribute)
	}

	// Store attributes to list value
	var someDiags diag.Diagnostics
	attrs := types.ObjectType{
		AttrTypes: OrchestratorConfigurationAttributeModel{}.AttributeTypes(ctx),
	}
	self.Attributes, someDiags = types.ListValueFrom(ctx, attrs, attributes)
	diags.Append(someDiags...)

	return diags
}

func (self OrchestratorConfigurationDataSourceModel) ToAPI(
	ctx context.Context,
) (OrchestratorConfigurationAPIModel, diag.Diagnostics) {

	diags := diag.Diagnostics{}
	attributesRaw := []OrchestratorConfigurationAttributeAPIModel{}

	// https://developer.hashicorp.com/terraform/plugin/framework/handling-data/types/list
	if self.Attributes.IsNull() || self.Attributes.IsUnknown() {
		diags.AddError(
			"Configuration error",
			fmt.Sprintf("Unable to manage %s, attributes is either null or unknown", self.String()))
	} else {
		// Extract attributes from list value and then convert to raw
		attributes := make(
			[]OrchestratorConfigurationAttributeModel, 0, len(self.Attributes.Elements()),
		)
		diags.Append(self.Attributes.ElementsAs(ctx, &attributes, false)...)
		if !diags.HasError() {
			for _, attribute := range attributes {
				attributeRaw, someDiags := attribute.ToAPI(ctx)
				attributesRaw = append(attributesRaw, attributeRaw)
				diags.Append(someDiags...)
			}
		}
	}

	return OrchestratorConfigurationAPIModel{
		Id:          self.Id.ValueString(),
		Name:        self.Name.ValueString(),
		CategoryId:  self.CategoryId.ValueString(),
		Description: self.Description.ValueString(),
		Version:     self.Version.ValueString(),
		Attributes:  attributesRaw,
	}, diags
}

// SecureStringChecksums returns the SHA-256 of each secure string to write, keyed by attribute
// name, and by attribute name followed by the element's index for an array's element
// (e.g. `passwords[1]`).
func (self OrchestratorConfigurationAPIModel) SecureStringChecksums() map[string]string {
	checksums := map[string]string{}
	for _, attribute := range self.Attributes {
		value := attribute.Value
		if value.SecureString != nil {
			checksums[attribute.Name] = SecretValueChecksum(value.SecureString.Value)
		}
		if value.Array == nil {
			continue
		}
		for index, element := range value.Array.Elements {
			if element.SecureString != nil {
				key := fmt.Sprintf("%s[%d]", attribute.Name, index)
				checksums[key] = SecretValueChecksum(element.SecureString.Value)
			}
		}
	}
	return checksums
}

// SecureStringsChanged returns whether the secure strings to write differ from those last written.
//
// No checksums at all (resource imported) counts as a change when there are secure strings: the
// platform returns them encrypted only.
func SecureStringsChanged(
	ctx context.Context,
	configChecksums map[string]string,
	stateChecksums types.Map,
) (bool, diag.Diagnostics) {
	if stateChecksums.IsNull() || stateChecksums.IsUnknown() {
		return len(configChecksums) > 0, nil
	}
	written := map[string]string{}
	diags := stateChecksums.ElementsAs(ctx, &written, false)
	return !maps.Equal(configChecksums, written), diags
}

// setSavedAt stores the time of the configuration's latest save recorded by its audit log, and
// returns whether the configuration was modified outside of Terraform: the event is later than
// the time stored.
//
// An event no later than the time stored changes nothing. Storing a first time (new resource,
// import, provider upgrade) returns false, and so does replacing a stored time that does not
// parse.
func (self *OrchestratorConfigurationModel) setSavedAt(event OrchestratorAuditEventAPIModel) bool {
	if self.SavedAt.IsNull() || self.SavedAt.IsUnknown() {
		self.SavedAt = types.StringValue(event.SavedAt())
		return false
	}
	stored, err := time.Parse(time.RFC3339, self.SavedAt.ValueString())
	if err == nil && !event.Time().After(stored) {
		return false
	}
	self.SavedAt = types.StringValue(event.SavedAt())
	return err == nil
}

// setSecureStringChecksums stores the checksums of the secure strings just written.
func (self *OrchestratorConfigurationModel) setSecureStringChecksums(
	ctx context.Context,
	written OrchestratorConfigurationAPIModel,
) diag.Diagnostics {
	var diags diag.Diagnostics
	self.SecureStringChecksums, diags = types.MapValueFrom(
		ctx,
		types.StringType,
		written.SecureStringChecksums(),
	)
	return diags
}
