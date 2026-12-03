// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Where the flavor profiles of the organization are listed.
const FLAVOR_PROFILES_PATH = "iaas/api/flavor-profiles"

// FlavorMappingAPIModel describes a flavor of a flavor profile. The API names the instance type
// either instanceType or name, depending on its version.
type FlavorMappingAPIModel struct {
	Id               string `json:"id"`
	Name             string `json:"name"`
	InstanceType     string `json:"instanceType"`
	CpuCount         *int64 `json:"cpuCount"`
	MemoryInMB       *int64 `json:"memoryInMB"`
	StorageType      string `json:"storageType"`
	NetworkType      string `json:"networkType"`
	BootDiskSizeInMB *int64 `json:"bootDiskSizeInMB"`
	DataDiskSizeInMB *int64 `json:"dataDiskSizeInMB"`
	DataDiskMaxCount *int64 `json:"dataDiskMaxCount"`
}

// FlavorProfileAPIModel describes the flavor profile API model.
type FlavorProfileAPIModel struct {
	Id               string `json:"id"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	ExternalRegionId string `json:"externalRegionId"`
	CloudAccountId   string `json:"cloudAccountId"`
	Owner            string `json:"owner"`
	OrgId            string `json:"orgId"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
	FlavorMappings   struct {
		Mapping map[string]FlavorMappingAPIModel `json:"mapping"`
	} `json:"flavorMappings"`
	Links map[string]LinkAPIModel `json:"_links"`
}

// FlavorMappingModel describes a flavor of a flavor profile.
type FlavorMappingModel struct {
	InstanceType     string `tfsdk:"instance_type"`
	CpuCount         *int64 `tfsdk:"cpu_count"`
	Memory           *int64 `tfsdk:"memory"`
	StorageType      string `tfsdk:"storage_type"`
	NetworkType      string `tfsdk:"network_type"`
	BootDiskSize     *int64 `tfsdk:"boot_disk_size"`
	DataDiskSize     *int64 `tfsdk:"data_disk_size"`
	DataDiskMaxCount *int64 `tfsdk:"data_disk_max_count"`
}

// FlavorProfileDataSourceModel describes the data source data model.
type FlavorProfileDataSourceModel struct {
	RegionId         types.String                  `tfsdk:"region_id"`
	Id               types.String                  `tfsdk:"id"`
	Name             types.String                  `tfsdk:"name"`
	Description      types.String                  `tfsdk:"description"`
	ExternalRegionId types.String                  `tfsdk:"external_region_id"`
	CloudAccountId   types.String                  `tfsdk:"cloud_account_id"`
	Owner            types.String                  `tfsdk:"owner"`
	OrgId            types.String                  `tfsdk:"org_id"`
	CreatedAt        types.String                  `tfsdk:"created_at"`
	UpdatedAt        types.String                  `tfsdk:"updated_at"`
	FlavorMappings   map[string]FlavorMappingModel `tfsdk:"flavor_mappings"`
}

func (self FlavorProfileDataSourceModel) String() string {
	return fmt.Sprintf("Flavor profile of region %s", self.RegionId.ValueString())
}

func (self *FlavorProfileDataSourceModel) FromAPI(raw FlavorProfileAPIModel) {
	self.Id = types.StringValue(raw.Id)
	self.Name = types.StringValue(raw.Name)
	self.Description = types.StringValue(raw.Description)
	self.ExternalRegionId = types.StringValue(raw.ExternalRegionId)
	self.CloudAccountId = types.StringValue(raw.CloudAccountId)
	self.Owner = types.StringValue(raw.Owner)
	self.OrgId = types.StringValue(raw.OrgId)
	self.CreatedAt = types.StringValue(raw.CreatedAt)
	self.UpdatedAt = types.StringValue(raw.UpdatedAt)

	self.FlavorMappings = make(map[string]FlavorMappingModel, len(raw.FlavorMappings.Mapping))
	for name, mapping := range raw.FlavorMappings.Mapping {
		instanceType := mapping.InstanceType
		if len(instanceType) == 0 {
			instanceType = mapping.Name
		}
		self.FlavorMappings[name] = FlavorMappingModel{
			InstanceType:     instanceType,
			CpuCount:         mapping.CpuCount,
			Memory:           mapping.MemoryInMB,
			StorageType:      mapping.StorageType,
			NetworkType:      mapping.NetworkType,
			BootDiskSize:     mapping.BootDiskSizeInMB,
			DataDiskSize:     mapping.DataDiskSizeInMB,
			DataDiskMaxCount: mapping.DataDiskMaxCount,
		}
	}
}
