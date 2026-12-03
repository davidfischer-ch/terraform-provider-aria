// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// A fake of the Terraform versions API holding what it was given, the way the platform does. The
// platform itself is not needed to check the resource goes through a whole life.
type fakeTerraformVersions struct {
	mutex    sync.Mutex
	versions map[string]map[string]any
	requests []string
	// The passwords received, in order: the platform never returns them.
	passwords []string
	counter   int
}

func (self *fakeTerraformVersions) handler(w http.ResponseWriter, r *http.Request) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	root := "/" + TERRAFORM_VERSIONS_PATH
	if r.URL.Path != root && !strings.HasPrefix(r.URL.Path, root+"/") {
		writeJSONStatus(w, http.StatusNotFound, map[string]any{})
		return
	}
	self.requests = append(self.requests, r.Method+" "+strings.TrimPrefix(r.URL.Path, root))
	id := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, root), "/")

	switch {
	case r.Method == http.MethodGet && id == "":
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		entries := []any{}
		for _, id := range slices.Sorted(maps.Keys(self.versions)) {
			entries = append(entries, self.versions[id])
		}
		start, end := min(page*100, len(entries)), min(page*100+100, len(entries))
		writeJSONStatus(w, http.StatusOK, map[string]any{
			"content": entries[start:end], "totalElements": len(entries),
		})
	case r.Method == http.MethodPost && id == "":
		body := self.decode(r)
		self.counter++
		body["id"] = "tv-" + strconv.Itoa(self.counter)
		body["createdBy"] = "admin"
		body["orgId"] = "org"
		body["createdAt"] = "2024-01-01T00:00:00Z"
		body["updatedAt"] = "2024-01-01T00:00:00Z"
		body["updatedBy"] = "admin"
		delete(body, "password")
		self.versions[body["id"].(string)] = body //nolint:forcetypeassert
		writeJSONStatus(w, http.StatusCreated, body)
	case r.Method == http.MethodGet:
		self.respond(w, id)
	case r.Method == http.MethodPatch:
		if _, found := self.versions[id]; !found {
			writeJSONStatus(w, http.StatusNotFound, map[string]any{})
			return
		}
		for key, value := range self.decode(r) {
			if key != "password" && key != "id" {
				self.versions[id][key] = value
			}
		}
		self.versions[id]["updatedAt"] = "2024-02-02T00:00:00Z"
		self.respond(w, id)
	case r.Method == http.MethodDelete:
		delete(self.versions, id)
		w.WriteHeader(http.StatusNoContent)
	default:
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]any{})
	}
}

func (self *fakeTerraformVersions) decode(r *http.Request) map[string]any {
	body := map[string]any{}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if password, found := body["password"].(string); found {
		self.passwords = append(self.passwords, password)
	}
	return body
}

func (self *fakeTerraformVersions) respond(w http.ResponseWriter, id string) {
	version, found := self.versions[id]
	if !found {
		writeJSONStatus(w, http.StatusNotFound, map[string]any{})
		return
	}
	writeJSONStatus(w, http.StatusOK, version)
}

func testAccTerraformVersionWithPassword(password string) string {
	return `
resource "aria_terraform_version" "test" {
  version         = "1.9.8"
  sha256_checksum = "def456"
  description     = "Pinned"
  enabled         = false
  authentication_type = "BASIC"
  username        = "robot"
  password        = "` + password + `"
}`
}

func TestAccTerraformVersionResourceAgainstFakeAPI(t *testing.T) {
	fake := &fakeTerraformVersions{versions: map[string]map[string]any{}}
	server := newFakeAPI(t, fake.handler)
	t.Setenv("ARIA_HOST", server.URL)
	t.Setenv("ARIA_ACCESS_TOKEN", "fake-token")
	t.Setenv("ARIA_REFRESH_TOKEN", "")

	const name = "aria_terraform_version.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create testing, what is left out is derived from the version
			{
				Config: `
resource "aria_terraform_version" "test" {
  version         = "1.9.8"
  sha256_checksum = "abc123"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(name, "id"),
					resource.TestCheckResourceAttr(name, "version", "1.9.8"),
					resource.TestCheckResourceAttr(name, "sha256_checksum", "abc123"),
					resource.TestCheckResourceAttr(name, "description", "Terraform version 1.9.8"),
					resource.TestCheckResourceAttr(
						name, "url",
						"https://releases.hashicorp.com/terraform/1.9.8/terraform_1.9.8_linux_amd64.zip"),
					resource.TestCheckResourceAttr(name, "authentication_type", "NONE"),
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttr(name, "created_by", "admin"),
					resource.TestCheckResourceAttr(name, "org_id", "org"),
				),
			},
			// Import testing, by identifier and by version
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateId:           "tv-1",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateId:           "1.9.8",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			{
				ResourceName:  name,
				ImportState:   true,
				ImportStateId: "0.0.1",
				ExpectError:   regexp.MustCompile(`0 matches by identifier or version,\s+expected 1\.[\s\S]*among:\s+1\.9\.8\s+\(tv-1\)`),
			},
			// Update testing, in place and without touching the other settings
			{
				Config: testAccTerraformVersionWithPassword("s3cr3t"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "tv-1"),
					resource.TestCheckResourceAttr(name, "sha256_checksum", "def456"),
					resource.TestCheckResourceAttr(name, "description", "Pinned"),
					resource.TestCheckResourceAttr(name, "enabled", "false"),
					resource.TestCheckResourceAttr(name, "authentication_type", "BASIC"),
					resource.TestCheckResourceAttr(name, "username", "robot"),
					// Write-only: never stored, only its checksum is
					resource.TestCheckNoResourceAttr(name, "password"),
					resource.TestCheckResourceAttr(
						name,
						"password_checksum",
						SecretValueChecksum("s3cr3t"),
					),
					resource.TestCheckResourceAttr(name, "updated_at", "2024-02-02T00:00:00Z"),
					// The URL derived at creation stays, the version did not change
					resource.TestCheckResourceAttr(
						name, "url",
						"https://releases.hashicorp.com/terraform/1.9.8/terraform_1.9.8_linux_amd64.zip"),
				),
			},
			// No-op testing, the password left out of the state makes no difference
			{
				Config: testAccTerraformVersionWithPassword("s3cr3t"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			// Changing the password alone updates the version
			{
				Config: testAccTerraformVersionWithPassword("n3w-s3cr3t"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr(
					name,
					"password_checksum",
					SecretValueChecksum("n3w-s3cr3t"),
				),
			},
			// Changing the version replaces the resource
			{
				Config: `
resource "aria_terraform_version" "test" {
  version         = "1.10.0"
  sha256_checksum = "def456"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "tv-2"),
					resource.TestCheckResourceAttr(name, "description", "Terraform version 1.10.0"),
					resource.TestMatchResourceAttr(name, "url", regexp.MustCompile(`/1\.10\.0/terraform_1\.10\.0_`)),
				),
			},
		},
	})

	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if len(fake.versions) != 0 {
		t.Errorf("versions left behind after the destroy: %v", fake.versions)
	}
	// The update is a PATCH of the identified version, as the module this replaces did.
	if !strings.Contains(strings.Join(fake.requests, "\n"), "PATCH /tv-1") {
		t.Errorf("requests = %v, want a PATCH of tv-1", fake.requests)
	}
	// The password is sent when set and when changed, and only then.
	if !slices.Equal(fake.passwords, []string{"s3cr3t", "n3w-s3cr3t"}) {
		t.Errorf("passwords received = %v, want [s3cr3t n3w-s3cr3t]", fake.passwords)
	}
}

// Removing the username clears it on the platform, the state then holds none.
func TestAccTerraformVersionResourceClearsUsernameAgainstFakeAPI(t *testing.T) {
	fake := &fakeTerraformVersions{versions: map[string]map[string]any{}}
	server := newFakeAPI(t, fake.handler)
	t.Setenv("ARIA_HOST", server.URL)
	t.Setenv("ARIA_ACCESS_TOKEN", "fake-token")
	t.Setenv("ARIA_REFRESH_TOKEN", "")

	const name = "aria_terraform_version.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccTerraformVersionWithPassword("s3cr3t"),
				Check:  resource.TestCheckResourceAttr(name, "username", "robot"),
			},
			{
				Config: `
resource "aria_terraform_version" "test" {
  version         = "1.9.8"
  sha256_checksum = "def456"
  description     = "Pinned"
  enabled         = false
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "id", "tv-1"),
					resource.TestCheckNoResourceAttr(name, "username"),
					func(*terraform.State) error {
						fake.mutex.Lock()
						defer fake.mutex.Unlock()
						if username := fake.versions["tv-1"]["username"]; username != "" {
							return fmt.Errorf("username on the platform = %v, want it cleared", username)
						}
						return nil
					},
				),
			},
		},
	})
}

// An empty description or url is refused when planned, rather than applied as the derived default.
func TestAccTerraformVersionResourceRefusesEmptyDerivedAgainstFakeAPI(t *testing.T) {
	fake := &fakeTerraformVersions{versions: map[string]map[string]any{}}
	server := newFakeAPI(t, fake.handler)
	t.Setenv("ARIA_HOST", server.URL)
	t.Setenv("ARIA_ACCESS_TOKEN", "fake-token")
	t.Setenv("ARIA_REFRESH_TOKEN", "")

	steps := []resource.TestStep{}
	for _, attribute := range []string{"description", "url"} {
		steps = append(steps, resource.TestStep{
			Config: `
resource "aria_terraform_version" "test" {
  version         = "1.9.8"
  sha256_checksum = "abc123"
  ` + attribute + ` = ""
}`,
			ExpectError: regexp.MustCompile(`Attribute ` + attribute + ` string length must be at least 1`),
		})
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

// A version modified outside of Terraform gets the configured password written again, the
// platform never returns it.
func TestAccTerraformVersionResourceRewritesPasswordModifiedOutsideAgainstFakeAPI(t *testing.T) {
	fake := &fakeTerraformVersions{versions: map[string]map[string]any{}}
	server := newFakeAPI(t, fake.handler)
	t.Setenv("ARIA_HOST", server.URL)
	t.Setenv("ARIA_ACCESS_TOKEN", "fake-token")
	t.Setenv("ARIA_REFRESH_TOKEN", "")

	const name = "aria_terraform_version.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccTerraformVersionWithPassword("s3cr3t"),
			},
			{
				PreConfig: func() {
					fake.mutex.Lock()
					defer fake.mutex.Unlock()
					fake.versions["tv-1"]["updatedAt"] = "2024-03-03T00:00:00Z"
				},
				Config: testAccTerraformVersionWithPassword("s3cr3t"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr(
					name,
					"password_checksum",
					SecretValueChecksum("s3cr3t"),
				),
			},
		},
	})

	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if !slices.Equal(fake.passwords, []string{"s3cr3t", "s3cr3t"}) {
		t.Errorf("passwords received = %v, want [s3cr3t s3cr3t]", fake.passwords)
	}
}
