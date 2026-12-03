// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// CatalogSourceImportModel describes the resource data model.
type CatalogSourceImportModel struct {
	Id            types.String `tfsdk:"id"`
	SourceId      types.String `tfsdk:"source_id"`
	Triggers      types.Map    `tfsdk:"triggers"`
	WaitImported  types.Bool   `tfsdk:"wait_imported"`
	ItemsFound    types.Int32  `tfsdk:"items_found"`
	ItemsImported types.Int32  `tfsdk:"items_imported"`
}

func (self CatalogSourceImportModel) String() string {
	return fmt.Sprintf("Import of Catalog Source %s", self.SourceId.ValueString())
}

// Source returns the catalog source to import, as the generic client helpers address it.
func (self CatalogSourceImportModel) Source() CatalogSourceModel {
	return CatalogSourceModel{
		Id:           self.SourceId,
		WaitImported: self.WaitImported,
	}
}

// FromSource keeps the outcome of the import.
func (self *CatalogSourceImportModel) FromSource(source CatalogSourceModel) {
	self.Id = self.SourceId
	self.ItemsFound = source.ItemsFound
	self.ItemsImported = source.ItemsImported
}
