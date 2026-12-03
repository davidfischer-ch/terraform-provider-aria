// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"encoding/json"
	"net/http"
	"regexp"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// A fake of the catalog sources API serving one source and recording every import.
type fakeCatalogSources struct {
	mutex   sync.Mutex
	source  map[string]any
	imports []map[string]any
	others  []string
}

func (self *fakeCatalogSources) handler(w http.ResponseWriter, r *http.Request) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/catalog/api/admin/sources/src-1":
		if self.source == nil {
			writeJSONStatus(w, http.StatusNotFound, map[string]any{})
			return
		}
		writeJSONStatus(w, http.StatusOK, self.source)
	case r.Method == http.MethodPost && r.URL.Path == "/catalog/api/admin/sources":
		body := map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		self.imports = append(self.imports, body)
		self.source["itemsFound"] = len(self.imports) + 1
		self.source["itemsImported"] = len(self.imports) + 1
		writeJSONStatus(w, http.StatusCreated, self.source)
	default:
		self.others = append(self.others, r.Method+" "+r.URL.Path)
		writeJSONStatus(w, http.StatusNotFound, map[string]any{})
	}
}

func testAccCatalogSourceImportConfig(version string) string {
	return `
resource "aria_catalog_source_import" "test" {
  source_id     = "src-1"
  wait_imported = false
  triggers = {
    version = "` + version + `"
  }
}`
}

func TestAccCatalogSourceImportResourceAgainstFakeAPI(t *testing.T) {
	fake := &fakeCatalogSources{source: map[string]any{
		"id":            "src-1",
		"name":          "Blueprints",
		"description":   "Cloud templates of the project",
		"typeId":        "com.vmw.blueprint",
		"projectId":     "project-1",
		"config":        map[string]any{"sourceProjectId": "project-1"},
		"createdAt":     "2024-01-01T00:00:00Z",
		"createdBy":     "admin",
		"lastUpdatedAt": "2024-01-01T00:00:00Z",
		"lastUpdatedBy": "admin",

		"lastImportStartedAt":   "2024-01-01T00:00:00Z",
		"lastImportCompletedAt": "2024-01-01T00:01:00Z",
		"itemsFound":            1,
		"itemsImported":         1,
	}}
	server := newFakeAPI(t, fake.handler)
	t.Setenv("ARIA_HOST", server.URL)
	t.Setenv("ARIA_ACCESS_TOKEN", "fake-token")
	t.Setenv("ARIA_REFRESH_TOKEN", "")

	const name = "aria_catalog_source_import.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create testing, the source is posted again
			{
				Config: testAccCatalogSourceImportConfig("1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "src-1"),
					resource.TestCheckResourceAttr(name, "items_found", "2"),
					resource.TestCheckResourceAttr(name, "items_imported", "2"),
				),
			},
			// No-op testing, nothing is imported again
			{
				Config: testAccCatalogSourceImportConfig("1"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			// A changed trigger imports the source again
			{
				Config: testAccCatalogSourceImportConfig("2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							name,
							plancheck.ResourceActionDestroyBeforeCreate,
						),
					},
				},
				Check: resource.TestCheckResourceAttr(name, "items_found", "3"),
			},
			// A source gone makes the next import fail
			{
				PreConfig: func() {
					fake.mutex.Lock()
					defer fake.mutex.Unlock()
					fake.source = nil
				},
				Config:      testAccCatalogSourceImportConfig("2"),
				ExpectError: regexp.MustCompile(`no such catalog source`),
			},
		},
	})

	fake.mutex.Lock()
	defer fake.mutex.Unlock()

	// Destroying it sends nothing, the source stays as it is.
	if len(fake.others) != 0 {
		t.Errorf("unexpected requests: %v", fake.others)
	}
	if len(fake.imports) != 2 {
		t.Fatalf("imports = %d, want 2", len(fake.imports))
	}
	// The source is posted as the platform holds it, read-only attributes left out.
	posted := fake.imports[0]
	for key, want := range map[string]any{
		"id":        "src-1",
		"name":      "Blueprints",
		"typeId":    "com.vmw.blueprint",
		"projectId": "project-1",
	} {
		if posted[key] != want {
			t.Errorf("posted %s = %v, want %v", key, posted[key], want)
		}
	}
	config, _ := posted["config"].(map[string]any)
	if config["sourceProjectId"] != "project-1" {
		t.Errorf("posted config = %v, want the source project", posted["config"])
	}
	for _, key := range []string{"createdAt", "createdBy", "itemsFound", "itemsImported"} {
		if _, found := posted[key]; found {
			t.Errorf("posted %s, a read-only attribute", key)
		}
	}
}
