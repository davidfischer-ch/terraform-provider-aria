// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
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
				"url": "https://releases.hashicorp.com/terraform/1.9.8/" +
					"terraform_1.9.8_linux_amd64.zip",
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

// orchestratorAuditLogsFixture is a response of GET /vco/api/audit-logs?objectId=<id> in the
// platform's shape: the newest event first.
const orchestratorAuditLogsFixture = `{
  "events": [
    {
      "audit-log": {
        "severity": "info",
        "short-description": "ConfigurationElement saved",
        "long-description": "ConfigurationElement 'Credentials' saved.",
        "user": "jdoe",
        "time-stamp": "2026-12-04T14:41:15.280+00:00",
        "time-stamp-val": 1796395275280,
        "origin": "0f5c3a4e-0000-4000-8000-000000000001",
        "origin-type": "ConfigurationElement"
      }
    },
    {
      "audit-log": {
        "severity": "info",
        "short-description": "ConfigurationElement created",
        "long-description": "ConfigurationElement 'Credentials' created.",
        "user": "jdoe",
        "time-stamp": "2026-12-04T14:12:03.042+00:00",
        "time-stamp-val": 1796393523042,
        "origin": "0f5c3a4e-0000-4000-8000-000000000001",
        "origin-type": "ConfigurationElement"
      }
    }
  ]
}`

// fakeAuditLog serves GET /vco/api/audit-logs as the platform does: the events of objectId, newest
// first, at most fetchLimit of them. A status, when set, is served instead of the events, and a
// body, when set, is served as is.
type fakeAuditLog struct {
	// Oldest first.
	events []OrchestratorAuditEventAPIModel
	status int
	body   string
}

// record appends an event about the element named name (e.g. action "saved" or "created"), one
// second after the previous event.
func (self *fakeAuditLog) record(objectId string, name string, action string, user string) {
	timestamp := int64(1796395275280)
	if count := len(self.events); count > 0 {
		timestamp = self.events[count-1].TimeStampVal + 1000
	}
	self.events = append(self.events, OrchestratorAuditEventAPIModel{
		Severity:         "info",
		ShortDescription: "ConfigurationElement " + action,
		LongDescription:  fmt.Sprintf("ConfigurationElement '%s' %s.", name, action),
		User:             user,
		TimeStamp:        time.UnixMilli(timestamp).UTC().Format("2006-01-02T15:04:05.000-07:00"),
		TimeStampVal:     timestamp,
		Origin:           objectId,
		OriginType:       "ConfigurationElement",
	})
}

func (self *fakeAuditLog) serve(w http.ResponseWriter, r *http.Request) {
	if self.status != 0 {
		writeJSONStatus(w, self.status, map[string]any{"message": http.StatusText(self.status)})
		return
	}
	if self.body != "" {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(self.body))
		return
	}
	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("fetchLimit"))
	objectId := query.Get("objectId")
	events := []OrchestratorAuditLogEntryAPIModel{}
	for index := len(self.events) - 1; index >= 0 && len(events) < limit; index-- {
		if event := self.events[index]; event.Origin == objectId {
			events = append(events, OrchestratorAuditLogEntryAPIModel{AuditLog: event})
		}
	}
	writeJSONStatus(w, http.StatusOK, OrchestratorAuditLogsAPIModel{Events: events})
}
