// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// RFC 3339 in UTC, to the millisecond: two saves within the same second remain ordered.
const ORCHESTRATOR_AUDIT_LOG_TIME_FORMAT = "2006-01-02T15:04:05.000Z07:00"

// OrchestratorAuditEventAPIModel describes an event of the Orchestrator audit log.
type OrchestratorAuditEventAPIModel struct {
	Severity         string `json:"severity"`
	ShortDescription string `json:"short-description"`
	LongDescription  string `json:"long-description"`
	User             string `json:"user"`
	TimeStamp        string `json:"time-stamp"`
	TimeStampVal     int64  `json:"time-stamp-val"`
	Origin           string `json:"origin"`
	OriginType       string `json:"origin-type"`
}

// OrchestratorAuditLogEntryAPIModel describes an entry of the Orchestrator audit log listing.
type OrchestratorAuditLogEntryAPIModel struct {
	AuditLog OrchestratorAuditEventAPIModel `json:"audit-log"`
}

// OrchestratorAuditLogsAPIModel describes the Orchestrator audit log listing.
type OrchestratorAuditLogsAPIModel struct {
	Events []OrchestratorAuditLogEntryAPIModel `json:"events"`
}

// Time returns when the event was recorded, in UTC.
func (self OrchestratorAuditEventAPIModel) Time() time.Time {
	return time.UnixMilli(self.TimeStampVal).UTC()
}

// SavedAt returns when the event was recorded, in ORCHESTRATOR_AUDIT_LOG_TIME_FORMAT.
func (self OrchestratorAuditEventAPIModel) SavedAt() string {
	return self.Time().Format(ORCHESTRATOR_AUDIT_LOG_TIME_FORMAT)
}

// Newest returns the newest event holding a time, and whether there is one.
func (self OrchestratorAuditLogsAPIModel) Newest() (OrchestratorAuditEventAPIModel, bool) {
	newest := OrchestratorAuditEventAPIModel{}
	for _, event := range self.Events {
		if event.AuditLog.TimeStampVal > newest.TimeStampVal {
			newest = event.AuditLog
		}
	}
	return newest, newest.TimeStampVal > 0
}

// ReadOrchestratorAuditEvent returns the newest event the Orchestrator audit log holds for the
// object, and whether there is one. An audit log absent (404) or forbidden (403) holds none.
func (self AriaClient) ReadOrchestratorAuditEvent(
	objectId string,
	description string,
) (OrchestratorAuditEventAPIModel, bool, diag.Diagnostics) {
	diags := diag.Diagnostics{}
	path := "vco/api/audit-logs"
	response, err := self.R(path).
		SetQueryParam("objectId", objectId).
		SetQueryParam("fetchLimit", "1").
		Get(path)
	err = self.HandleAPIResponse(response, err, []int{200, 403, 404})
	if err == nil && response.StatusCode() != 200 {
		self.Debug(
			"No audit log of %s (status %d), its version alone is compared",
			description, response.StatusCode())
		return OrchestratorAuditEventAPIModel{}, false, diags
	}

	var logs OrchestratorAuditLogsAPIModel
	if err == nil {
		err = json.Unmarshal(response.Body(), &logs)
	}
	if err != nil {
		diags.AddError(
			"Client error",
			fmt.Sprintf("Unable to read the audit log of %s, got error: %s", description, err))
		return OrchestratorAuditEventAPIModel{}, false, diags
	}

	event, found := logs.Newest()
	if !found {
		self.Debug("No save of %s in its audit log", description)
	}
	return event, found, diags
}
