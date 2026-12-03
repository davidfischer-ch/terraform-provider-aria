// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestTerraformVersionToAPIDerivesWhatIsLeftOut(t *testing.T) {
	version := TerraformVersionModel{
		Version:            types.StringValue("1.9.8"),
		SHA256Checksum:     types.StringValue("abc"),
		Description:        types.StringUnknown(),
		URL:                types.StringUnknown(),
		AuthenticationType: types.StringValue("NONE"),
		Enabled:            types.BoolValue(true),
	}

	raw := version.ToAPI(types.StringNull())

	if raw.Description != "Terraform version 1.9.8" {
		t.Errorf("description = %q", raw.Description)
	}
	want := "https://releases.hashicorp.com/terraform/1.9.8/terraform_1.9.8_linux_amd64.zip"
	if raw.URL != want {
		t.Errorf("url = %q, want %q", raw.URL, want)
	}
}

func TestTerraformVersionToAPIKeepsWhatIsGiven(t *testing.T) {
	version := TerraformVersionModel{
		Version:     types.StringValue("1.9.8"),
		Description: types.StringValue("Mine"),
		URL:         types.StringValue("https://mirror.example.net/terraform.zip"),
	}

	raw := version.ToAPI(types.StringValue("s3cr3t"))

	if raw.Description != "Mine" || raw.URL != "https://mirror.example.net/terraform.zip" {
		t.Errorf("description = %q, url = %q", raw.Description, raw.URL)
	}
	if raw.Password != "s3cr3t" {
		t.Errorf("password = %q, want it sent", raw.Password)
	}
}

func TestTerraformVersionFromAPIKeepsTheConfiguredUsername(t *testing.T) {
	version := TerraformVersionModel{Username: types.StringValue("robot")}

	// The platform leaves the username out.
	version.FromAPI(TerraformVersionAPIModel{Id: "tv-1", Version: "1.9.8"})

	if version.Username.ValueString() != "robot" {
		t.Errorf("username = %q, want robot", version.Username)
	}
	if version.Id.ValueString() != "tv-1" {
		t.Errorf("id = %q, want tv-1", version.Id.ValueString())
	}
}

func TestTerraformVersionPasswordChanged(t *testing.T) {
	checksum := types.StringValue(SecretValueChecksum("s3cr3t"))
	cases := []struct {
		name     string
		password types.String
		checksum types.String
		changed  bool
	}{
		{"same password", types.StringValue("s3cr3t"), checksum, false},
		{"other password", types.StringValue("other"), checksum, true},
		{"password not known yet", types.StringUnknown(), checksum, true},
		{"password configured after an import", types.StringValue("s3cr3t"), types.StringNull(), true},
		{"password removed", types.StringNull(), checksum, true},
		{"no password at all", types.StringNull(), types.StringNull(), false},
	}
	for _, c := range cases {
		if got := TerraformVersionPasswordChanged(c.password, c.checksum); got != c.changed {
			t.Errorf("%s: changed = %v, want %v", c.name, got, c.changed)
		}
	}
}

func TestTerraformVersionLockKey(t *testing.T) {
	version := TerraformVersionModel{Version: types.StringValue("1.9.8")}
	if got := version.LockKey(); got != "terraform-version-1.9.8" {
		t.Errorf("before creation = %q, want it keyed by version", got)
	}
	version.Id = types.StringValue("tv-1")
	if got := version.LockKey(); got != "terraform-version-tv-1" {
		t.Errorf("after creation = %q, want it keyed by identifier", got)
	}
}
