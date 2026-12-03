// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Where the Terraform versions of the organization are listed.
const TERRAFORM_VERSIONS_PATH = "blueprint/api/blueprint-integrations/terraform/versions"

// TerraformVersionAPIModel describes the Terraform version API model. What the platform maintains
// is left out of the requests.
type TerraformVersionAPIModel struct {
	Id                 string `json:"id,omitempty"`
	Version            string `json:"version"`
	Description        string `json:"description"`
	URL                string `json:"url"`
	AuthenticationType string `json:"authenticationType"`
	Username           string `json:"username"` // Sent even empty, which clears it
	Password           string `json:"password,omitempty"`
	SHA256Checksum     string `json:"sha256Checksum"`
	Enabled            bool   `json:"enabled"`
	CreatedAt          string `json:"createdAt,omitempty"`
	CreatedBy          string `json:"createdBy,omitempty"`
	UpdatedAt          string `json:"updatedAt,omitempty"`
	UpdatedBy          string `json:"updatedBy,omitempty"`
	OrgId              string `json:"orgId,omitempty"`
}

// TerraformVersionEntryModel describes a Terraform version as listed by the data source.
type TerraformVersionEntryModel struct {
	Id                 string `tfsdk:"id"`
	Version            string `tfsdk:"version"`
	Description        string `tfsdk:"description"`
	URL                string `tfsdk:"url"`
	AuthenticationType string `tfsdk:"authentication_type"`
	SHA256Checksum     string `tfsdk:"sha256_checksum"`
	Enabled            bool   `tfsdk:"enabled"`
	CreatedAt          string `tfsdk:"created_at"`
	CreatedBy          string `tfsdk:"created_by"`
	UpdatedAt          string `tfsdk:"updated_at"`
	UpdatedBy          string `tfsdk:"updated_by"`
	OrgId              string `tfsdk:"org_id"`
}

// TerraformVersionsDataSourceModel describes the data source data model.
type TerraformVersionsDataSourceModel struct {
	Items []TerraformVersionEntryModel `tfsdk:"items"`
}

func TerraformVersionEntryFromAPI(raw TerraformVersionAPIModel) TerraformVersionEntryModel {
	return TerraformVersionEntryModel{
		Id:                 raw.Id,
		Version:            raw.Version,
		Description:        raw.Description,
		URL:                raw.URL,
		AuthenticationType: raw.AuthenticationType,
		SHA256Checksum:     raw.SHA256Checksum,
		Enabled:            raw.Enabled,
		CreatedAt:          raw.CreatedAt,
		CreatedBy:          raw.CreatedBy,
		UpdatedAt:          raw.UpdatedAt,
		UpdatedBy:          raw.UpdatedBy,
		OrgId:              raw.OrgId,
	}
}

// TerraformVersionModel describes the resource data model.
type TerraformVersionModel struct {
	Id                 types.String `tfsdk:"id"`
	Version            types.String `tfsdk:"version"`
	Description        types.String `tfsdk:"description"`
	URL                types.String `tfsdk:"url"`
	AuthenticationType types.String `tfsdk:"authentication_type"`
	Username           types.String `tfsdk:"username"`
	Password           types.String `tfsdk:"password"`
	PasswordChecksum   types.String `tfsdk:"password_checksum"`
	SHA256Checksum     types.String `tfsdk:"sha256_checksum"`
	Enabled            types.Bool   `tfsdk:"enabled"`
	CreatedAt          types.String `tfsdk:"created_at"`
	CreatedBy          types.String `tfsdk:"created_by"`
	UpdatedAt          types.String `tfsdk:"updated_at"`
	UpdatedBy          types.String `tfsdk:"updated_by"`
	OrgId              types.String `tfsdk:"org_id"`
}

func (self TerraformVersionModel) String() string {
	return fmt.Sprintf(
		"Terraform Version %s (%s)",
		self.Id.ValueString(),
		self.Version.ValueString())
}

// Return an appropriate key that can be used for naming mutexes.
// Create: Version can be used to prevent concurrent creation of the same version.
// Read Update Delete: Identifier can be used to prevent concurrent modifications on the instance.
func (self TerraformVersionModel) LockKey() string {
	if len(self.Id.ValueString()) == 0 {
		return "terraform-version-" + self.Version.ValueString()
	}
	return "terraform-version-" + self.Id.ValueString()
}

func (self TerraformVersionModel) CreatePath() string {
	return TERRAFORM_VERSIONS_PATH
}

func (self TerraformVersionModel) ReadPath() string {
	return TERRAFORM_VERSIONS_PATH + "/" + self.Id.ValueString()
}

func (self TerraformVersionModel) UpdatePath() string {
	return self.ReadPath()
}

func (self TerraformVersionModel) DeletePath() string {
	return self.ReadPath()
}

// Where HashiCorp serves the Linux binary of a release, the one the platform runs.
func TerraformVersionDefaultURL(version string) string {
	return fmt.Sprintf(
		"https://releases.hashicorp.com/terraform/%[1]s/terraform_%[1]s_linux_amd64.zip", version)
}

func (self *TerraformVersionModel) FromAPI(raw TerraformVersionAPIModel) {
	self.Id = types.StringValue(raw.Id)
	self.Version = types.StringValue(raw.Version)
	self.Description = types.StringValue(raw.Description)
	self.URL = types.StringValue(raw.URL)
	self.AuthenticationType = types.StringValue(raw.AuthenticationType)
	// The username is the configuration's: the response may leave it out, and a username the
	// configuration cleared stays cleared.
	if !self.Username.IsNull() && len(raw.Username) > 0 {
		self.Username = types.StringValue(raw.Username)
	}
	self.SHA256Checksum = types.StringValue(raw.SHA256Checksum)
	self.Enabled = types.BoolValue(raw.Enabled)
	self.CreatedAt = types.StringValue(raw.CreatedAt)
	self.CreatedBy = types.StringValue(raw.CreatedBy)
	self.UpdatedAt = types.StringValue(raw.UpdatedAt)
	self.UpdatedBy = types.StringValue(raw.UpdatedBy)
	self.OrgId = types.StringValue(raw.OrgId)
}

// ToAPI returns the version to write, with the password taken from the configuration (write-only).
func (self TerraformVersionModel) ToAPI(password types.String) TerraformVersionAPIModel {
	version := self.Version.ValueString()

	// What the configuration leaves out is derived from the version.
	description := self.Description.ValueString()
	if len(description) == 0 {
		description = "Terraform version " + version
	}
	url := self.URL.ValueString()
	if len(url) == 0 {
		url = TerraformVersionDefaultURL(version)
	}

	return TerraformVersionAPIModel{
		Id:                 self.Id.ValueString(),
		Version:            version,
		Description:        description,
		URL:                url,
		AuthenticationType: self.AuthenticationType.ValueString(),
		Username:           self.Username.ValueString(),
		Password:           password.ValueString(),
		SHA256Checksum:     self.SHA256Checksum.ValueString(),
		Enabled:            self.Enabled.ValueBool(),
	}
}

// SetPasswordChecksum stores the checksum of the password just written, none without a password.
func (self *TerraformVersionModel) SetPasswordChecksum(password types.String) {
	if password.IsNull() {
		self.PasswordChecksum = types.StringNull()
		return
	}
	self.PasswordChecksum = types.StringValue(SecretValueChecksum(password.ValueString()))
}

// TerraformVersionPasswordChanged returns whether the configured password differs from the one
// last written, the absence of both being no change.
func TerraformVersionPasswordChanged(configPassword types.String, stateChecksum types.String) bool {
	if configPassword.IsNull() {
		return !stateChecksum.IsNull()
	}
	return SecretValueChanged(configPassword, stateChecksum)
}
