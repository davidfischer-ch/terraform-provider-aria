// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// OrchestratorConfigurationSecureStringModel describes the resource data model.
type OrchestratorConfigurationSecureStringModel struct {
	Value types.String `tfsdk:"value"`
}

// OrchestratorConfigurationSecureStringAPIModel describes the resource API model.
type OrchestratorConfigurationSecureStringAPIModel struct {
	Value       string `json:"value"`
	IsPlainText bool   `json:"isPlainText"`
}

// FromAPI keeps nothing of what the platform returns: its encrypted form of the value.
func (self *OrchestratorConfigurationSecureStringModel) FromAPI() {
	self.Value = types.StringNull()
}

// ToAPI sends the value in plain text, the platform encrypts it.
func (self OrchestratorConfigurationSecureStringModel) ToAPI() OrchestratorConfigurationSecureStringAPIModel {
	return OrchestratorConfigurationSecureStringAPIModel{
		Value:       self.Value.ValueString(),
		IsPlainText: true,
	}
}

// Utils -------------------------------------------------------------------------------------------

// Used to convert structure to a types.Object.
func (self OrchestratorConfigurationSecureStringModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"value": types.StringType,
	}
}
