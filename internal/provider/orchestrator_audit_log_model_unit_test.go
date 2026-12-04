// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
)

func TestOrchestratorAuditLogsNewest(t *testing.T) {
	var logs OrchestratorAuditLogsAPIModel
	if err := json.Unmarshal([]byte(orchestratorAuditLogsFixture), &logs); err != nil {
		t.Fatalf("unable to parse the fixture: %s", err)
	}
	CheckEqual(t, len(logs.Events), 2)

	event, found := logs.Newest()
	CheckEqual(t, found, true)
	CheckEqual(t, event.ShortDescription, "ConfigurationElement saved")
	CheckEqual(t, event.User, "jdoe")
	CheckEqual(t, event.Origin, "0f5c3a4e-0000-4000-8000-000000000001")
	CheckEqual(t, event.OriginType, "ConfigurationElement")
	CheckEqual(t, event.SavedAt(), "2026-12-04T14:41:15.280Z")

	// Milliseconds kept: two saves within the same second remain ordered
	CheckEqual(
		t,
		OrchestratorAuditEventAPIModel{TimeStampVal: 1796395275281}.Time().After(event.Time()),
		true,
	)
}

// The newest event is found whatever the order of the listing.
func TestOrchestratorAuditLogsNewestUnordered(t *testing.T) {
	logs := OrchestratorAuditLogsAPIModel{
		Events: []OrchestratorAuditLogEntryAPIModel{
			{AuditLog: OrchestratorAuditEventAPIModel{User: "first", TimeStampVal: 1000}},
			{AuditLog: OrchestratorAuditEventAPIModel{User: "newest", TimeStampVal: 3000}},
			{AuditLog: OrchestratorAuditEventAPIModel{User: "second", TimeStampVal: 2000}},
		},
	}
	event, found := logs.Newest()
	CheckEqual(t, found, true)
	CheckEqual(t, event.User, "newest")
	CheckEqual(t, event.SavedAt(), "1970-01-01T00:00:03.000Z")
}

// An empty log, or events without a time, hold no save.
func TestOrchestratorAuditLogsNewestNone(t *testing.T) {
	for _, body := range []string{
		`{}`,
		`{"events":[]}`,
		`{"events":[{"audit-log":{"user":"jdoe","short-description":"saved"}}]}`,
		`{"events":[{}]}`,
	} {
		var logs OrchestratorAuditLogsAPIModel
		if err := json.Unmarshal([]byte(body), &logs); err != nil {
			t.Fatalf("unable to parse %s: %s", body, err)
		}
		_, found := logs.Newest()
		CheckEqual(t, found, false)
	}
}

// auditLogClient returns a client of a fake platform serving the audit log with handler, and the
// queries the audit log received.
func auditLogClient(
	t *testing.T,
	handler http.HandlerFunc,
) (*AriaClient, *[]url.Values) {
	t.Helper()
	queries := &[]url.Values{}
	server := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/vco/api/audit-logs" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		*queries = append(*queries, r.URL.Query())
		handler(w, r)
	})
	return newTestClient(t, server.URL), queries
}

func TestReadOrchestratorAuditEvent(t *testing.T) {
	audit := &fakeAuditLog{}
	audit.record("cfg-1", "Credentials", "created", "terraform")
	audit.record("cfg-2", "Other", "created", "terraform")
	audit.record("cfg-1", "Credentials", "saved", "jdoe")
	audit.record("cfg-2", "Other", "saved", "terraform")
	client, queries := auditLogClient(t, audit.serve)

	event, found, diags := client.ReadOrchestratorAuditEvent("cfg-1", "Credentials")
	checkNoDiags(t, diags)
	CheckEqual(t, found, true)
	CheckEqual(t, event.User, "jdoe")
	CheckEqual(t, event.ShortDescription, "ConfigurationElement saved")
	CheckEqual(t, event.TimeStampVal, audit.events[2].TimeStampVal)

	// Only the newest event of the object is requested
	CheckEqual(t, len(*queries), 1)
	CheckEqual(t, (*queries)[0].Get("objectId"), "cfg-1")
	CheckEqual(t, (*queries)[0].Get("fetchLimit"), "1")

	// No event of the object
	_, found, diags = client.ReadOrchestratorAuditEvent("cfg-3", "Missing")
	checkNoDiags(t, diags)
	CheckEqual(t, found, false)
}

// An audit log absent (404) or forbidden (403) holds no save, and is no error.
func TestReadOrchestratorAuditEventUnavailable(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusForbidden} {
		audit := &fakeAuditLog{status: status}
		audit.record("cfg-1", "Credentials", "created", "terraform")
		client, _ := auditLogClient(t, audit.serve)
		_, found, diags := client.ReadOrchestratorAuditEvent("cfg-1", "Credentials")
		CheckEqual(t, len(diags), 0)
		CheckEqual(t, found, false)
	}
}

// Any other failure to read the audit log is an error.
func TestReadOrchestratorAuditEventFailure(t *testing.T) {
	for _, audit := range []*fakeAuditLog{
		{status: http.StatusUnauthorized},
		{status: http.StatusInternalServerError},
		{status: http.StatusBadGateway},
		{body: `{"events":[{"audit-log":`},
		{body: `<html>Service Unavailable</html>`},
	} {
		audit.record("cfg-1", "Credentials", "created", "terraform")
		client, _ := auditLogClient(t, audit.serve)
		_, found, diags := client.ReadOrchestratorAuditEvent("cfg-1", "Credentials")
		CheckEqual(t, diags.HasError(), true)
		CheckEqual(t, found, false)
	}
}
