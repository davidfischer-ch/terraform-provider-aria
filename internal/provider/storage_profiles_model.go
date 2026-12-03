// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Where the storage profiles of the organization are listed.
const STORAGE_PROFILES_PATH = "iaas/api/storage-profiles"

// StorageProfileAPIModel describes the storage profile API model.
type StorageProfileAPIModel struct {
	Id                 string                  `json:"id"`
	Name               string                  `json:"name"`
	Description        string                  `json:"description"`
	DefaultItem        bool                    `json:"defaultItem"`
	SupportsEncryption bool                    `json:"supportsEncryption"`
	ExternalRegionId   string                  `json:"externalRegionId"`
	CloudAccountId     string                  `json:"cloudAccountId"`
	Tags               []TagAPIModel           `json:"tags"`
	DiskProperties     map[string]string       `json:"diskProperties"`
	Owner              string                  `json:"owner"`
	OrgId              string                  `json:"orgId"`
	CreatedAt          string                  `json:"createdAt"`
	UpdatedAt          string                  `json:"updatedAt"`
	Links              map[string]LinkAPIModel `json:"_links"`
}

// StorageProfileEntryModel describes a storage profile as listed by the data source.
type StorageProfileEntryModel struct {
	Id                 string            `tfsdk:"id"`
	Name               string            `tfsdk:"name"`
	Description        string            `tfsdk:"description"`
	DefaultItem        bool              `tfsdk:"default_item"`
	SupportsEncryption bool              `tfsdk:"supports_encryption"`
	ExternalRegionId   string            `tfsdk:"external_region_id"`
	RegionId           string            `tfsdk:"region_id"`
	CloudAccountId     string            `tfsdk:"cloud_account_id"`
	Tags               []TagEntryModel   `tfsdk:"tags"`
	DiskProperties     map[string]string `tfsdk:"disk_properties"`
	Owner              string            `tfsdk:"owner"`
	OrgId              string            `tfsdk:"org_id"`
	CreatedAt          string            `tfsdk:"created_at"`
	UpdatedAt          string            `tfsdk:"updated_at"`
}

// StorageProfilesDataSourceModel describes the data source data model.
type StorageProfilesDataSourceModel struct {
	RegionId types.String               `tfsdk:"region_id"`
	Items    []StorageProfileEntryModel `tfsdk:"items"`
}

func (self StorageProfilesDataSourceModel) String() string {
	if regionId := self.RegionId.ValueString(); len(regionId) > 0 {
		return fmt.Sprintf("Storage profiles of region %s", regionId)
	}
	return "Storage profiles"
}

func StorageProfileEntryFromAPI(raw StorageProfileAPIModel) StorageProfileEntryModel {
	entry := StorageProfileEntryModel{
		Id:                 raw.Id,
		Name:               raw.Name,
		Description:        raw.Description,
		DefaultItem:        raw.DefaultItem,
		SupportsEncryption: raw.SupportsEncryption,
		ExternalRegionId:   raw.ExternalRegionId,
		RegionId:           RegionIdFromLinks(raw.Links),
		CloudAccountId:     raw.CloudAccountId,
		Tags:               TagEntriesFromAPI(raw.Tags),
		DiskProperties:     raw.DiskProperties,
		Owner:              raw.Owner,
		OrgId:              raw.OrgId,
		CreatedAt:          raw.CreatedAt,
		UpdatedAt:          raw.UpdatedAt,
	}
	if entry.DiskProperties == nil {
		entry.DiskProperties = map[string]string{}
	}
	return entry
}
