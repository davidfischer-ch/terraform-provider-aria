// Copyright (c) State of Geneva (Switzerland)
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Fixture ----------------------------------------------------------------------------------------

func secureStringAPI(value string) *OrchestratorConfigurationSecureStringAPIModel {
	return &OrchestratorConfigurationSecureStringAPIModel{Value: value, IsPlainText: true}
}

// configurationAPI returns a configuration holding a string, a secure string and an array of
// secure strings.
func configurationAPI(password string, tokens ...string) OrchestratorConfigurationAPIModel {
	elements := []OrchestratorConfigurationArrayElementAPIModel{}
	for _, token := range tokens {
		elements = append(
			elements,
			OrchestratorConfigurationArrayElementAPIModel{SecureString: secureStringAPI(token)},
		)
	}
	return OrchestratorConfigurationAPIModel{
		Id:          "cfg-1",
		Name:        "ARIA_PROVIDER_TEST_CONFIG",
		Description: "",
		CategoryId:  "cat-1",
		Version:     "1.0.0",
		Attributes: []OrchestratorConfigurationAttributeAPIModel{
			{
				Name: "url",
				Type: "string",
				Value: OrchestratorConfigurationAttributeValueAPIModel{
					String: &OrchestratorConfigurationStringAPIModel{Value: "https://example.org"},
				},
			},
			{
				Name: "password",
				Type: "SecureString",
				Value: OrchestratorConfigurationAttributeValueAPIModel{
					SecureString: secureStringAPI(password),
				},
			},
			{
				Name: "tokens",
				Type: "Array/SecureString",
				Value: OrchestratorConfigurationAttributeValueAPIModel{
					Array: &OrchestratorConfigurationArrayAPIModel{Elements: elements},
				},
			},
		},
	}
}

// encrypted returns what the platform returns for the configuration: encrypted secure strings.
func encrypted(raw OrchestratorConfigurationAPIModel) OrchestratorConfigurationAPIModel {
	out := raw
	out.Attributes = []OrchestratorConfigurationAttributeAPIModel{}
	for _, attribute := range raw.Attributes {
		value := attribute.Value
		if value.SecureString != nil {
			value.SecureString = &OrchestratorConfigurationSecureStringAPIModel{
				Value: "ENCRYPTED(" + value.SecureString.Value + ")",
			}
		}
		if value.Array != nil {
			elements := []OrchestratorConfigurationArrayElementAPIModel{}
			for _, element := range value.Array.Elements {
				if element.SecureString != nil {
					element.SecureString = &OrchestratorConfigurationSecureStringAPIModel{
						Value: "ENCRYPTED(" + element.SecureString.Value + ")",
					}
				}
				elements = append(elements, element)
			}
			value.Array = &OrchestratorConfigurationArrayAPIModel{Elements: elements}
		}
		attribute.Value = value
		out.Attributes = append(out.Attributes, attribute)
	}
	return out
}

// withSecureStrings copies the secure strings of raw into the attributes of the model, as the
// configuration holds them (the model built from the API holds none).
func withSecureStrings(
	ctx context.Context,
	t *testing.T,
	model *OrchestratorConfigurationModel,
	raw OrchestratorConfigurationAPIModel,
) {
	t.Helper()
	secureObject := func(value string) types.Object {
		object, diags := types.ObjectValueFrom(
			ctx,
			OrchestratorConfigurationSecureStringModel{}.AttributeTypes(),
			OrchestratorConfigurationSecureStringModel{Value: types.StringValue(value)},
		)
		checkNoDiags(t, diags)
		return object
	}

	attributes := []OrchestratorConfigurationAttributeModel{}
	checkNoDiags(t, model.Attributes.ElementsAs(ctx, &attributes, false))
	for index, attributeRaw := range raw.Attributes {
		value := OrchestratorConfigurationAttributeValueModel{}
		checkNoDiags(t, attributes[index].Value.As(ctx, &value, basetypes.ObjectAsOptions{}))
		if attributeRaw.Value.SecureString != nil {
			value.SecureString = secureObject(attributeRaw.Value.SecureString.Value)
		}
		if attributeRaw.Value.Array != nil {
			array := OrchestratorConfigurationArrayModel{}
			checkNoDiags(t, value.Array.As(ctx, &array, basetypes.ObjectAsOptions{}))
			elements := []OrchestratorConfigurationArrayElementModel{}
			checkNoDiags(t, array.Elements.ElementsAs(ctx, &elements, false))
			for elementIndex, elementRaw := range attributeRaw.Value.Array.Elements {
				if elementRaw.SecureString != nil {
					elements[elementIndex].SecureString = secureObject(elementRaw.SecureString.Value)
				}
			}
			var diags diag.Diagnostics
			array.Elements, diags = types.ListValueFrom(
				ctx,
				types.ObjectType{AttrTypes: OrchestratorConfigurationArrayElementModel{}.AttributeTypes()},
				elements,
			)
			checkNoDiags(t, diags)
			value.Array, diags = types.ObjectValueFrom(ctx, array.AttributeTypes(), array)
			checkNoDiags(t, diags)
		}
		var diags diag.Diagnostics
		attributes[index].Value, diags = types.ObjectValueFrom(ctx, value.AttributeTypes(ctx), value)
		checkNoDiags(t, diags)
	}
	var diags diag.Diagnostics
	model.Attributes, diags = types.ListValueFrom(
		ctx,
		types.ObjectType{AttrTypes: OrchestratorConfigurationAttributeModel{}.AttributeTypes(ctx)},
		attributes,
	)
	checkNoDiags(t, diags)
}

func checkNoDiags(t *testing.T, diags interface{ HasError() bool }) {
	t.Helper()
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
}

// fakeVRO serves one configuration, as the platform does: secure strings come back encrypted.
type fakeVRO struct {
	stored    OrchestratorConfigurationAPIModel
	versionId string
	written   []OrchestratorConfigurationAPIModel
}

func (self *fakeVRO) serve(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/vco/api/configurations":
			var raw OrchestratorConfigurationAPIModel
			_ = json.Unmarshal(body, &raw)
			raw.Id = "cfg-1"
			self.written = append(self.written, raw)
			self.stored = raw
			self.versionId = "sha-created"
			w.Header().Set("x-vro-changeset-sha", self.versionId)
			writeJSONStatus(w, http.StatusCreated, encrypted(self.stored))
		case r.Method == http.MethodPut && r.URL.Path == "/vco/api/configurations/cfg-1":
			var raw OrchestratorConfigurationAPIModel
			_ = json.Unmarshal(body, &raw)
			self.written = append(self.written, raw)
			self.stored = raw
			self.versionId = "sha-updated"
			w.Header().Set("x-vro-changeset-sha", self.versionId)
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/vco/api/configurations/cfg-1":
			w.Header().Set("x-vro-changeset-sha", self.versionId)
			writeJSON(w, encrypted(self.stored))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

// configurationTest drives the real resource against a fake vRO.
type configurationTest struct {
	ctx      context.Context
	t        *testing.T
	vro      *fakeVRO
	resource *OrchestratorConfigurationResource
	schema   resource.SchemaResponse
}

func newConfigurationTest(t *testing.T) *configurationTest {
	t.Helper()
	ctx := t.Context()
	vro := &fakeVRO{}
	srv := vro.serve(t)
	t.Cleanup(srv.Close)

	client := &AriaClient{
		Host:               srv.URL,
		AccessToken:        "fake-token",
		OKAPICallsLogLevel: "DEBUG",
		KOAPICallsLogLevel: "WARN",
		Context:            ctx,
	}
	checkNoDiags(t, client.Init())

	res, ok := NewOrchestratorConfigurationResource().(*OrchestratorConfigurationResource)
	if !ok {
		t.Fatal("NewOrchestratorConfigurationResource() returned an unexpected type")
	}
	res.client = client

	self := &configurationTest{ctx: ctx, t: t, vro: vro, resource: res}
	self.resource.Schema(ctx, resource.SchemaRequest{}, &self.schema)
	checkNoDiags(t, self.schema.Diagnostics)
	return self
}

// raw returns the Terraform value of a model.
func (self *configurationTest) raw(model *OrchestratorConfigurationModel) tftypes.Value {
	self.t.Helper()
	state := tfsdk.State{
		Schema: self.schema.Schema,
		Raw:    tftypes.NewValue(self.schema.Schema.Type().TerraformType(self.ctx), nil),
	}
	checkNoDiags(self.t, state.Set(self.ctx, model))
	return state.Raw
}

// model returns what Terraform plans and configures for raw: the plan without the secure strings
// (write-only), the configuration with them.
func (self *configurationTest) model(
	raw OrchestratorConfigurationAPIModel,
	versionId types.String,
	checksums types.Map,
) (tfsdk.Plan, tfsdk.Config) {
	self.t.Helper()
	planned := OrchestratorConfigurationModel{}
	planned.SecureStringChecksums = checksums
	planned.ForceDelete = types.BoolValue(false)
	response := &resty.Response{RawResponse: &http.Response{Header: http.Header{}}}
	checkNoDiags(self.t, planned.FromAPI(self.ctx, raw, response))
	planned.VersionId = versionId
	if raw.Id == "" {
		planned.Id = types.StringUnknown()
	}

	configured := planned
	withSecureStrings(self.ctx, self.t, &configured, raw)
	configured.Id = types.StringNull()
	configured.VersionId = types.StringNull()
	configured.ForceDelete = types.BoolNull()
	configured.SecureStringChecksums = types.MapNull(types.StringType)

	return tfsdk.Plan{Schema: self.schema.Schema, Raw: self.raw(&planned)},
		tfsdk.Config{Schema: self.schema.Schema, Raw: self.raw(&configured)}
}

func (self *configurationTest) create(raw OrchestratorConfigurationAPIModel) tfsdk.State {
	self.t.Helper()
	raw.Id = ""
	plan, config := self.model(raw, types.StringUnknown(), types.MapUnknown(types.StringType))
	resp := resource.CreateResponse{State: tfsdk.State{Schema: self.schema.Schema}}
	self.resource.Create(
		self.ctx,
		resource.CreateRequest{Plan: plan, Config: config},
		&resp,
	)
	checkNoDiags(self.t, resp.Diagnostics)
	return resp.State
}

func (self *configurationTest) read(state tfsdk.State) tfsdk.State {
	self.t.Helper()
	resp := resource.ReadResponse{State: state}
	self.resource.Read(self.ctx, resource.ReadRequest{State: state}, &resp)
	checkNoDiags(self.t, resp.Diagnostics)
	return resp.State
}

// plan returns the plan Terraform would make for raw, given the state.
func (self *configurationTest) plan(
	state tfsdk.State,
	raw OrchestratorConfigurationAPIModel,
) tfsdk.Plan {
	self.t.Helper()
	var stateModel OrchestratorConfigurationModel
	checkNoDiags(self.t, state.Get(self.ctx, &stateModel))
	plan, config := self.model(raw, stateModel.VersionId, stateModel.SecureStringChecksums)
	resp := resource.ModifyPlanResponse{Plan: plan}
	self.resource.ModifyPlan(
		self.ctx,
		resource.ModifyPlanRequest{State: state, Plan: plan, Config: config},
		&resp,
	)
	checkNoDiags(self.t, resp.Diagnostics)
	return resp.Plan
}

func (self *configurationTest) update(
	state tfsdk.State,
	raw OrchestratorConfigurationAPIModel,
) tfsdk.State {
	self.t.Helper()
	plan := self.plan(state, raw)
	_, config := self.model(raw, types.StringUnknown(), types.MapUnknown(types.StringType))
	resp := resource.UpdateResponse{State: state}
	self.resource.Update(
		self.ctx,
		resource.UpdateRequest{State: state, Plan: plan, Config: config},
		&resp,
	)
	checkNoDiags(self.t, resp.Diagnostics)
	return resp.State
}

// checksums returns the secure string checksums stored in the state.
func (self *configurationTest) checksums(state tfsdk.State) types.Map {
	self.t.Helper()
	var checksums types.Map
	checkNoDiags(
		self.t,
		state.GetAttribute(self.ctx, path.Root("secure_string_checksums"), &checksums),
	)
	return checksums
}

// planned returns whether the plan proposes to write the configuration again.
func (self *configurationTest) planned(plan tfsdk.Plan) bool {
	self.t.Helper()
	var checksums types.Map
	checkNoDiags(
		self.t,
		plan.GetAttribute(self.ctx, path.Root("secure_string_checksums"), &checksums),
	)
	return checksums.IsUnknown()
}

// expectedChecksums returns the checksums of the secure strings of raw.
func (self *configurationTest) expectedChecksums(password string, tokens ...string) types.Map {
	self.t.Helper()
	checksums, diags := types.MapValueFrom(
		self.ctx,
		types.StringType,
		configurationAPI(password, tokens...).SecureStringChecksums(),
	)
	checkNoDiags(self.t, diags)
	return checksums
}

// Tests ------------------------------------------------------------------------------------------

func TestOrchestratorConfigurationSecureStringChecksums(t *testing.T) {
	CheckDeepEqual(
		t,
		configurationAPI("p", "a", "b").SecureStringChecksums(),
		map[string]string{
			"password":  SecretValueChecksum("p"),
			"tokens[0]": SecretValueChecksum("a"),
			"tokens[1]": SecretValueChecksum("b"),
		},
	)
	CheckDeepEqual(
		t,
		OrchestratorConfigurationAPIModel{}.SecureStringChecksums(),
		map[string]string{},
	)
}

func TestSecureStringsChanged(t *testing.T) {
	ctx := t.Context()
	written := configurationAPI("p", "a").SecureStringChecksums()
	stored, diags := types.MapValueFrom(ctx, types.StringType, written)
	checkNoDiags(t, diags)

	check := func(config map[string]string, state types.Map, expected bool) {
		t.Helper()
		changed, diags := SecureStringsChanged(ctx, config, state)
		checkNoDiags(t, diags)
		CheckEqual(t, changed, expected)
	}
	check(written, stored, false)
	check(configurationAPI("q", "a").SecureStringChecksums(), stored, true)
	check(configurationAPI("p", "b").SecureStringChecksums(), stored, true)
	check(configurationAPI("p", "a", "b").SecureStringChecksums(), stored, true)
	// No checksums (import, configuration modified outside of Terraform): cannot be verified
	check(written, types.MapNull(types.StringType), true)
	// No checksums and no secure strings (state written by an older provider): nothing to write
	check(map[string]string{}, types.MapNull(types.StringType), false)
}

func TestOrchestratorConfigurationModifiedOutside(t *testing.T) {
	versionId := types.StringValue("sha-1")
	CheckEqual(t, OrchestratorConfigurationModifiedOutside(versionId, "sha-1"), false)
	CheckEqual(t, OrchestratorConfigurationModifiedOutside(versionId, "sha-2"), true)
	// Import: nothing stored to compare with
	CheckEqual(t, OrchestratorConfigurationModifiedOutside(types.StringNull(), "sha-2"), false)
}

func TestOrchestratorConfigurationSchemaIsValid(t *testing.T) {
	checkNoDiags(t, OrchestratorConfigurationSchema().ValidateImplementation(t.Context()))
}

func TestOrchestratorConfigurationResourceSecureStrings(t *testing.T) {
	test := newConfigurationTest(t)

	// Create: the secure strings are sent in plain text, only their checksums are kept
	state := test.create(configurationAPI("p", "a", "b"))
	CheckEqual(t, len(test.vro.written), 1)
	CheckDeepEqual(t, test.vro.written[0].Attributes[1].Value.SecureString, secureStringAPI("p"))
	CheckDeepEqual(
		t,
		test.vro.written[0].Attributes[2].Value.Array.Elements[1].SecureString,
		secureStringAPI("b"),
	)
	CheckEqual(t, test.checksums(state).Equal(test.expectedChecksums("p", "a", "b")), true)
	var value types.String
	checkNoDiags(
		t,
		state.GetAttribute(
			t.Context(),
			path.Root("attributes").
				AtListIndex(1).
				AtName("value").
				AtName("secure_string").
				AtName("value"),
			&value,
		),
	)
	CheckEqual(t, value.IsNull(), true)

	// Read: the encrypted secure strings returned by the platform make no difference
	state = test.read(state)
	CheckEqual(t, test.planned(test.plan(state, configurationAPI("p", "a", "b"))), false)

	// A changed secure string, inside an array or not, plans an update
	CheckEqual(t, test.planned(test.plan(state, configurationAPI("q", "a", "b"))), true)
	CheckEqual(t, test.planned(test.plan(state, configurationAPI("p", "a", "c"))), true)

	// Update: the secure strings are sent again, with the new one
	state = test.update(state, configurationAPI("q", "a", "b"))
	CheckEqual(t, len(test.vro.written), 2)
	CheckDeepEqual(t, test.vro.written[1].Attributes[1].Value.SecureString, secureStringAPI("q"))
	CheckEqual(t, test.checksums(state).Equal(test.expectedChecksums("q", "a", "b")), true)
	state = test.read(state)
	CheckEqual(t, test.planned(test.plan(state, configurationAPI("q", "a", "b"))), false)

	// Modified outside of Terraform: the next plan overwrites the configuration
	test.vro.versionId = "sha-somebody-else"
	state = test.read(state)
	CheckEqual(t, test.checksums(state).IsNull(), true)
	CheckEqual(t, test.planned(test.plan(state, configurationAPI("q", "a", "b"))), true)
}
