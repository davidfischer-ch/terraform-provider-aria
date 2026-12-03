// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

// DeploymentResourceTypeAPIModel describes the deployment resource type API model. Its provider
// schema, a JSON schema of the resource, is left aside.
type DeploymentResourceTypeAPIModel struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Description string `json:"description"`
	ProviderId  string `json:"providerId"`
	AccountType string `json:"accountType"`
	Composable  bool   `json:"composable"`
	OrgId       string `json:"orgId"`
	ProjectId   string `json:"projectId"`
	CreatedAt   string `json:"createdAt"`
	CreatedBy   string `json:"createdBy"`
	UpdatedAt   string `json:"updatedAt"`
	UpdatedBy   string `json:"updatedBy"`
}

// DeploymentResourceTypeEntryModel describes a deployment resource type as listed by the data
// source.
type DeploymentResourceTypeEntryModel struct {
	Id          string `tfsdk:"id"`
	Name        string `tfsdk:"name"`
	DisplayName string `tfsdk:"display_name"`
	Description string `tfsdk:"description"`
	ProviderId  string `tfsdk:"provider_id"`
	AccountType string `tfsdk:"account_type"`
	Composable  bool   `tfsdk:"composable"`
	OrgId       string `tfsdk:"org_id"`
	ProjectId   string `tfsdk:"project_id"`
	CreatedAt   string `tfsdk:"created_at"`
	CreatedBy   string `tfsdk:"created_by"`
	UpdatedAt   string `tfsdk:"updated_at"`
	UpdatedBy   string `tfsdk:"updated_by"`
}

// DeploymentResourceTypesDataSourceModel describes the data source data model.
type DeploymentResourceTypesDataSourceModel struct {
	Items []DeploymentResourceTypeEntryModel `tfsdk:"items"`
}

func DeploymentResourceTypeEntryFromAPI(
	raw DeploymentResourceTypeAPIModel,
) DeploymentResourceTypeEntryModel {
	return DeploymentResourceTypeEntryModel(raw)
}
