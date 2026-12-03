// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// APIListDataSourceModel describes the data source data model.
type APIListDataSourceModel struct {
	Path       types.String  `tfsdk:"path"`
	Query      types.Map     `tfsdk:"query"`
	Sort       types.List    `tfsdk:"sort"`
	PageSize   types.Int64   `tfsdk:"page_size"`
	APIVersion types.String  `tfsdk:"api_version"`
	Kind       types.String  `tfsdk:"kind"`
	Total      types.Int64   `tfsdk:"total"`
	Items      types.Dynamic `tfsdk:"items"`
}

func (self APIListDataSourceModel) String() string {
	return fmt.Sprintf("Listing %s", self.Path.ValueString())
}

// Return the options of the walk the configuration sets.
func (self APIListDataSourceModel) Options(ctx context.Context) (APIListOptions, diag.Diagnostics) {
	diags := diag.Diagnostics{}
	options := APIListOptions{
		Path:     self.Path.ValueString(),
		PageSize: int(self.PageSize.ValueInt64()),
	}
	if !self.APIVersion.IsNull() {
		options.APIVersion = self.APIVersion.ValueStringPointer()
	}
	if !self.Query.IsNull() {
		diags.Append(self.Query.ElementsAs(ctx, &options.Query, false)...)
	}
	if !self.Sort.IsNull() {
		diags.Append(self.Sort.ElementsAs(ctx, &options.Sort, false)...)
	}
	return options, diags
}

func (self *APIListDataSourceModel) FromResult(
	ctx context.Context,
	result APIListResult,
) diag.Diagnostics {

	items, diags := JSONToValue(ctx, result.Items)
	if diags.HasError() {
		return diags
	}
	self.Kind = types.StringValue(result.Kind)
	self.Total = types.Int64Value(int64(result.Total))
	self.Items = types.DynamicValue(items)
	return diags
}
