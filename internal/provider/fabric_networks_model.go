// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Where the fabric networks of the organization are listed.
const FABRIC_NETWORKS_PATH = "iaas/api/fabric-networks"

// FabricNetworkAPIModel describes the fabric network API model.
type FabricNetworkAPIModel struct {
	Id               string                  `json:"id"`
	Name             string                  `json:"name"`
	Description      string                  `json:"description"`
	ExternalId       string                  `json:"externalId"`
	ExternalRegionId string                  `json:"externalRegionId"`
	Cidr             string                  `json:"cidr"`
	IPv6Cidr         string                  `json:"ipv6Cidr"`
	IsPublic         bool                    `json:"isPublic"`
	IsDefault        bool                    `json:"isDefault"`
	ZoneId           string                  `json:"zoneId"`
	NetworkDomainId  string                  `json:"networkDomainId"`
	CloudAccountIds  []string                `json:"cloudAccountIds"`
	Tags             []TagAPIModel           `json:"tags"`
	CustomProperties map[string]string       `json:"customProperties"`
	Owner            string                  `json:"owner"`
	OrgId            string                  `json:"orgId"`
	CreatedAt        string                  `json:"createdAt"`
	UpdatedAt        string                  `json:"updatedAt"`
	Links            map[string]LinkAPIModel `json:"_links"`
}

// FabricNetworkEntryModel describes a fabric network as listed by the data source.
type FabricNetworkEntryModel struct {
	Id               string            `tfsdk:"id"`
	Name             string            `tfsdk:"name"`
	Description      string            `tfsdk:"description"`
	ExternalId       string            `tfsdk:"external_id"`
	ExternalRegionId string            `tfsdk:"external_region_id"`
	RegionId         string            `tfsdk:"region_id"`
	Cidr             string            `tfsdk:"cidr"`
	IPv6Cidr         string            `tfsdk:"ipv6_cidr"`
	IsPublic         bool              `tfsdk:"is_public"`
	IsDefault        bool              `tfsdk:"is_default"`
	ZoneId           string            `tfsdk:"zone_id"`
	NetworkDomainId  string            `tfsdk:"network_domain_id"`
	CloudAccountIds  []string          `tfsdk:"cloud_account_ids"`
	Tags             []TagEntryModel   `tfsdk:"tags"`
	CustomProperties map[string]string `tfsdk:"custom_properties"`
	Owner            string            `tfsdk:"owner"`
	OrgId            string            `tfsdk:"org_id"`
	CreatedAt        string            `tfsdk:"created_at"`
	UpdatedAt        string            `tfsdk:"updated_at"`
}

// FabricNetworksDataSourceModel describes the data source data model.
type FabricNetworksDataSourceModel struct {
	RegionId types.String              `tfsdk:"region_id"`
	Ids      types.Set                 `tfsdk:"ids"`
	Items    []FabricNetworkEntryModel `tfsdk:"items"`
}

func (self FabricNetworksDataSourceModel) String() string {
	if regionId := self.RegionId.ValueString(); len(regionId) > 0 {
		return fmt.Sprintf("Fabric networks of region %s", regionId)
	}
	return "Fabric networks"
}

func FabricNetworkEntryFromAPI(raw FabricNetworkAPIModel) FabricNetworkEntryModel {
	entry := FabricNetworkEntryModel{
		Id:               raw.Id,
		Name:             raw.Name,
		Description:      raw.Description,
		ExternalId:       raw.ExternalId,
		ExternalRegionId: raw.ExternalRegionId,
		RegionId:         RegionIdFromLinks(raw.Links),
		Cidr:             raw.Cidr,
		IPv6Cidr:         raw.IPv6Cidr,
		IsPublic:         raw.IsPublic,
		IsDefault:        raw.IsDefault,
		ZoneId:           raw.ZoneId,
		NetworkDomainId:  raw.NetworkDomainId,
		CloudAccountIds:  raw.CloudAccountIds,
		Tags:             TagEntriesFromAPI(raw.Tags),
		CustomProperties: raw.CustomProperties,
		Owner:            raw.Owner,
		OrgId:            raw.OrgId,
		CreatedAt:        raw.CreatedAt,
		UpdatedAt:        raw.UpdatedAt,
	}
	if entry.CloudAccountIds == nil {
		entry.CloudAccountIds = []string{}
	}
	if entry.CustomProperties == nil {
		entry.CustomProperties = map[string]string{}
	}
	return entry
}

// Return the fabric networks having one of the identifiers, in the order of the listing. An
// identifier matching none is an error: it comes from a profile that claims to hold the network.
func SelectFabricNetworksByIds(
	networks []FabricNetworkAPIModel,
	ids []string,
	description string,
) ([]FabricNetworkAPIModel, diag.Diagnostics) {

	diags := diag.Diagnostics{}
	matches := []FabricNetworkAPIModel{}
	found := map[string]bool{}
	for _, network := range networks {
		if slices.Contains(ids, network.Id) {
			matches = append(matches, network)
			found[network.Id] = true
		}
	}

	missing := []string{}
	for _, id := range ids {
		if !found[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		diags.AddError(
			"Client error",
			fmt.Sprintf(
				"Unable to get %s, no such fabric network: %s.", description, strings.Join(missing, ", ")))
	}
	return matches, diags
}
