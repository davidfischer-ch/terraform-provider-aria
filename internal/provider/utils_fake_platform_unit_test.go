// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
)

const (
	fakeRegionOne   = "11111111-1111-1111-1111-111111111111"
	fakeRegionTwo   = "22222222-2222-2222-2222-222222222222"
	fakeRegionThree = "33333333-3333-3333-3333-333333333333"
)

// Return the HATEOAS links of an entity defined in the region.
func fakeRegionLinks(regionId string) map[string]any {
	return map[string]any{
		"region": map[string]any{"href": "/iaas/api/regions/" + regionId},
	}
}

// Return the listings the fake platform serves, by path. Entries are served by page, as the
// platform does.
func fakeListings() map[string][]any {
	return map[string][]any{
		"/iaas/api/flavor-profiles": {
			map[string]any{
				"id": "fp-1", "name": "Region one", "description": "Flavors of region one",
				"externalRegionId": "Datacenter:one", "cloudAccountId": "ca-1",
				"owner": "admin", "orgId": "org", "createdAt": "2024-01-01", "updatedAt": "2024-01-02",
				"_links": fakeRegionLinks(fakeRegionOne),
				"flavorMappings": map[string]any{
					"mapping": map[string]any{
						"RedHat-S": map[string]any{"instanceType": "small", "cpuCount": 2, "memoryInMB": 4096},
						"Named":    map[string]any{"name": "named-type", "cpuCount": 1},
					},
				},
			},
			map[string]any{
				"id": "fp-2", "name": "Region two", "_links": fakeRegionLinks(fakeRegionTwo),
				"flavorMappings": map[string]any{"mapping": map[string]any{}},
			},
			map[string]any{
				"id": "fp-3a", "name": "Region three A", "_links": fakeRegionLinks(fakeRegionThree),
			},
			map[string]any{
				"id": "fp-3b", "name": "Region three B", "_links": fakeRegionLinks(fakeRegionThree),
			},
		},
		"/iaas/api/fabric-networks": {
			map[string]any{
				"id": "fn-1", "name": "net-a", "externalId": "network-1", "cidr": "10.0.1.0/24",
				"isPublic": false, "isDefault": true, "cloudAccountIds": []any{"ca-1"},
				"tags": []any{
					map[string]any{"key": "vlan_id", "value": "101"},
					map[string]any{"key": "subnet_id", "value": "s-1"},
				},
				"customProperties": map[string]any{"dvsUuid": "abc"},
				"_links":           fakeRegionLinks(fakeRegionOne),
			},
			map[string]any{
				"id": "fn-2", "name": "net-b", "cidr": "10.0.2.0/24",
				"_links": fakeRegionLinks(fakeRegionOne),
			},
			map[string]any{
				"id": "fn-3", "name": "net-c", "cidr": "10.0.3.0/24",
				"_links": fakeRegionLinks(fakeRegionTwo),
			},
		},
		"/iaas/api/storage-profiles": {
			map[string]any{
				"id": "sp-1", "name": "gold", "defaultItem": true, "supportsEncryption": true,
				"tags":           []any{map[string]any{"key": "tier", "value": "gold"}},
				"diskProperties": map[string]any{"provisioningType": "thin"},
				"_links":         fakeRegionLinks(fakeRegionOne),
			},
			map[string]any{"id": "sp-2", "name": "silver", "_links": fakeRegionLinks(fakeRegionTwo)},
		},
		"/blueprint/api/blueprint-integrations/terraform/versions": {
			map[string]any{
				"id": "tv-1", "version": "1.9.8", "description": "Terraform version 1.9.8",
				"url":                "https://releases.hashicorp.com/terraform/1.9.8/terraform_1.9.8_linux_amd64.zip",
				"authenticationType": "NONE", "sha256Checksum": "abc123", "enabled": true,
				"createdBy": "admin", "orgId": "org",
			},
			map[string]any{"id": "tv-2", "version": "1.10.0", "enabled": false},
		},
		"/catalog/api/types": {
			map[string]any{
				"id": "com.vmw.abx.actions", "name": "Extensibility actions",
				"baseUri": "http://abx", "iconId": "icon-1", "createdBy": "abx",
			},
			map[string]any{"id": "com.vmw.vro.workflow", "name": "Orchestrator workflow"},
		},
		"/deployment/api/resource-types": {
			map[string]any{
				"id": "Cloud.vSphere.Machine", "name": "Cloud.vSphere.Machine",
				"displayName": "Machine", "composable": true, "providerId": "prov",
				"schema": map[string]any{"type": "object"},
			},
			map[string]any{"id": "Cloud.Network", "name": "Cloud.Network"},
		},
	}
}

// startFakePlatform serves the listings, two entries per page whatever the size requested, and
// points the provider at it. The IaaS API pages with $skip and ignores page, the others page with
// page.
func startFakePlatform(t *testing.T) {
	t.Helper()
	listings := fakeListings()
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		entries, found := listings[r.URL.Path]
		if !found {
			writeJSONStatus(w, http.StatusNotFound, map[string]any{"message": "unknown path"})
			return
		}
		var start int
		if strings.HasPrefix(r.URL.Path, "/iaas/") {
			start, _ = strconv.Atoi(r.URL.Query().Get("$skip"))
		} else {
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			start = page * 2
		}
		start, end := min(start, len(entries)), min(start+2, len(entries))
		writeJSONStatus(w, http.StatusOK, map[string]any{
			"content":       entries[start:end],
			"totalElements": len(entries),
		})
	})
	t.Setenv("ARIA_HOST", server.URL)
	t.Setenv("ARIA_ACCESS_TOKEN", "fake-token")
	t.Setenv("ARIA_REFRESH_TOKEN", "")
}
