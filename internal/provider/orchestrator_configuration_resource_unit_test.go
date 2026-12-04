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

// fakeVRO serves one configuration, as the platform does: secure strings come back encrypted, the
// changeset changes with the version only, and the audit log records each write.
type fakeVRO struct {
	stored  OrchestratorConfigurationAPIModel
	written []OrchestratorConfigurationAPIModel
	audit   fakeAuditLog
}

func (self *fakeVRO) changeset() string {
	return "sha-" + self.stored.Version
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
			self.audit.record(raw.Id, raw.Name, "created", "terraform")
			w.Header().Set("x-vro-changeset-sha", self.changeset())
			writeJSONStatus(w, http.StatusCreated, encrypted(self.stored))
		case r.Method == http.MethodPut && r.URL.Path == "/vco/api/configurations/cfg-1":
			var raw OrchestratorConfigurationAPIModel
			_ = json.Unmarshal(body, &raw)
			self.written = append(self.written, raw)
			self.stored = raw
			self.audit.record("cfg-1", raw.Name, "saved", "terraform")
			w.Header().Set("x-vro-changeset-sha", self.changeset())
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/vco/api/configurations/cfg-1":
			w.Header().Set("x-vro-changeset-sha", self.changeset())
			writeJSON(w, encrypted(self.stored))
		case r.Method == http.MethodGet && r.URL.Path == "/vco/api/audit-logs":
			self.audit.serve(w, r)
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
	state, diags := self.tryCreate(raw)
	checkNoDiags(self.t, diags)
	return state
}

// tryCreate returns the state and the diagnostics of a create, whatever they are.
func (self *configurationTest) tryCreate(
	raw OrchestratorConfigurationAPIModel,
) (tfsdk.State, diag.Diagnostics) {
	self.t.Helper()
	raw.Id = ""
	plan, config := self.model(raw, types.StringUnknown(), types.MapUnknown(types.StringType))
	checkNoDiags(self.t, plan.SetAttribute(self.ctx, path.Root("saved_at"), types.StringUnknown()))
	resp := resource.CreateResponse{State: tfsdk.State{Schema: self.schema.Schema}}
	self.resource.Create(
		self.ctx,
		resource.CreateRequest{Plan: plan, Config: config},
		&resp,
	)
	return resp.State, resp.Diagnostics
}

func (self *configurationTest) read(state tfsdk.State) tfsdk.State {
	self.t.Helper()
	state, diags := self.tryRead(state)
	checkNoDiags(self.t, diags)
	return state
}

// tryRead returns the state and the diagnostics of a read, whatever they are.
func (self *configurationTest) tryRead(state tfsdk.State) (tfsdk.State, diag.Diagnostics) {
	self.t.Helper()
	resp := resource.ReadResponse{State: state}
	self.resource.Read(self.ctx, resource.ReadRequest{State: state}, &resp)
	return resp.State, resp.Diagnostics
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
	checkNoDiags(self.t, plan.SetAttribute(self.ctx, path.Root("saved_at"), self.savedAt(state)))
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
	state, diags := self.tryUpdate(state, raw)
	checkNoDiags(self.t, diags)
	return state
}

// tryUpdate returns the state and the diagnostics of an update, whatever they are.
func (self *configurationTest) tryUpdate(
	state tfsdk.State,
	raw OrchestratorConfigurationAPIModel,
) (tfsdk.State, diag.Diagnostics) {
	self.t.Helper()
	plan := self.plan(state, raw)
	_, config := self.model(raw, types.StringUnknown(), types.MapUnknown(types.StringType))
	resp := resource.UpdateResponse{State: state}
	self.resource.Update(
		self.ctx,
		resource.UpdateRequest{State: state, Plan: plan, Config: config},
		&resp,
	)
	return resp.State, resp.Diagnostics
}

// savedAt returns the time of the configuration's latest save held by a state or a plan.
func (self *configurationTest) savedAt(
	data interface {
		GetAttribute(context.Context, path.Path, any) diag.Diagnostics
	},
) types.String {
	self.t.Helper()
	var savedAt types.String
	checkNoDiags(self.t, data.GetAttribute(self.ctx, path.Root("saved_at"), &savedAt))
	return savedAt
}

// recordedAt returns the time of the newest event of the fake audit log, as saved_at holds it.
func (self *configurationTest) recordedAt() types.String {
	self.t.Helper()
	events := self.vro.audit.events
	return types.StringValue(events[len(events)-1].SavedAt())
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
	// No checksums (import): cannot be verified
	check(written, types.MapNull(types.StringType), true)
	// No checksums and no secure strings (state written by an older provider): nothing to write
	check(map[string]string{}, types.MapNull(types.StringType), false)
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

	// Saved in the Orchestrator client: the version read differs from the configured one, which
	// plans an update, and the checksums of the secure strings last written stay
	test.vro.stored.Version = "1.0.1"
	state = test.read(state)
	var version types.String
	checkNoDiags(t, state.GetAttribute(t.Context(), path.Root("version"), &version))
	CheckEqual(t, version.ValueString(), "1.0.1")
	CheckEqual(t, test.checksums(state).Equal(test.expectedChecksums("q", "a", "b")), true)
}

// A configuration modified outside of Terraform, as its audit log records, is planned to be written
// again, secure strings included, although its version stays.
func TestOrchestratorConfigurationResourceSavedOutside(t *testing.T) {
	test := newConfigurationTest(t)
	config := configurationAPI("p", "a", "b")

	// Create stores the time of the creation
	state := test.create(config)
	created := test.recordedAt()
	CheckEqual(t, test.savedAt(state), created)

	// Read without a new event: nothing to write
	state = test.read(state)
	CheckEqual(t, test.savedAt(state), created)
	plan := test.plan(state, config)
	CheckEqual(t, test.planned(plan), false)
	CheckEqual(t, test.savedAt(plan), created)

	// Saved in the Orchestrator client, its version unchanged: the checksums are dropped
	test.vro.audit.record("cfg-1", config.Name, "saved", "jdoe")
	saved := test.recordedAt()
	state = test.read(state)
	CheckEqual(t, test.savedAt(state), saved)
	CheckEqual(t, test.checksums(state).IsNull(), true)
	plan = test.plan(state, config)
	CheckEqual(t, test.planned(plan), true)
	CheckEqual(t, test.savedAt(plan).IsUnknown(), true)

	// The update stores the time of its own save, and leaves nothing to write
	state = test.update(state, config)
	CheckEqual(t, len(test.vro.written), 2)
	CheckDeepEqual(t, test.vro.written[1].Attributes[1].Value.SecureString, secureStringAPI("p"))
	CheckEqual(t, test.savedAt(state), test.recordedAt())
	CheckEqual(t, test.checksums(state).Equal(test.expectedChecksums("p", "a", "b")), true)
	state = test.read(state)
	CheckEqual(t, test.planned(test.plan(state, config)), false)

	// An event older than the save stored (log rewritten) changes nothing
	latest := test.savedAt(state)
	test.vro.audit.events = test.vro.audit.events[:1]
	state = test.read(state)
	CheckEqual(t, test.savedAt(state), latest)
	CheckEqual(t, test.planned(test.plan(state, config)), false)
}

// On a state without saved_at (imported, or written before the attribute existed), the first read
// records the time of the latest save, and nothing is planned.
func TestOrchestratorConfigurationResourceSavedAtFirstRead(t *testing.T) {
	test := newConfigurationTest(t)
	config := configurationAPI("p", "a", "b")
	state := test.create(config)
	checkNoDiags(t, state.SetAttribute(t.Context(), path.Root("saved_at"), types.StringNull()))

	test.vro.audit.record("cfg-1", config.Name, "saved", "jdoe")
	state = test.read(state)
	CheckEqual(t, test.savedAt(state), test.recordedAt())
	CheckEqual(t, test.checksums(state).Equal(test.expectedChecksums("p", "a", "b")), true)
	CheckEqual(t, test.planned(test.plan(state, config)), false)
}

// With an audit log absent, forbidden or empty, the resource keeps saved_at as it is, behaves as
// without the audit log, and reports no diagnostic.
func TestOrchestratorConfigurationResourceAuditLogUnavailable(t *testing.T) {
	for name, audit := range map[string]fakeAuditLog{
		"absent":    {status: http.StatusNotFound},
		"forbidden": {status: http.StatusForbidden},
		"empty":     {body: `{"events":[]}`},
	} {
		t.Run(name, func(t *testing.T) {
			test := newConfigurationTest(t)
			config := configurationAPI("p", "a", "b")

			// Unavailable on create: saved_at stays null
			test.vro.audit = audit
			state, diags := test.tryCreate(config)
			CheckEqual(t, len(diags), 0)
			CheckEqual(t, test.savedAt(state).IsNull(), true)
			CheckEqual(t, test.checksums(state).Equal(test.expectedChecksums("p", "a", "b")), true)

			// Unavailable on read and update: the time stored stays
			test = newConfigurationTest(t)
			state = test.create(config)
			created := test.recordedAt()
			test.vro.audit.record("cfg-1", config.Name, "saved", "jdoe")
			test.vro.audit.status, test.vro.audit.body = audit.status, audit.body

			state, diags = test.tryRead(state)
			CheckEqual(t, len(diags), 0)
			CheckEqual(t, test.savedAt(state), created)
			CheckEqual(t, test.checksums(state).Equal(test.expectedChecksums("p", "a", "b")), true)
			plan := test.plan(state, config)
			CheckEqual(t, test.planned(plan), false)
			CheckEqual(t, test.savedAt(plan), created)

			state, diags = test.tryUpdate(state, configurationAPI("q", "a", "b"))
			CheckEqual(t, len(diags), 0)
			CheckEqual(t, test.savedAt(state), created)
			CheckEqual(t, test.checksums(state).Equal(test.expectedChecksums("q", "a", "b")), true)
		})
	}
}

// Any other failure to read the audit log is reported as an error, and a configuration created
// stays in the state.
func TestOrchestratorConfigurationResourceAuditLogFailure(t *testing.T) {
	for name, audit := range map[string]fakeAuditLog{
		"server error": {status: http.StatusInternalServerError},
		"malformed":    {body: `{"events":[{"audit-log":`},
	} {
		t.Run(name, func(t *testing.T) {
			test := newConfigurationTest(t)
			config := configurationAPI("p", "a", "b")
			test.vro.audit = audit

			state, diags := test.tryCreate(config)
			CheckEqual(t, diags.HasError(), true)
			var id types.String
			checkNoDiags(t, state.GetAttribute(t.Context(), path.Root("id"), &id))
			CheckEqual(t, id.ValueString(), "cfg-1")

			test.vro.audit.status, test.vro.audit.body = 0, ""
			state = test.read(state)
			test.vro.audit.status, test.vro.audit.body = audit.status, audit.body

			_, diags = test.tryRead(state)
			CheckEqual(t, diags.HasError(), true)
			_, diags = test.tryUpdate(state, configurationAPI("q", "a", "b"))
			CheckEqual(t, diags.HasError(), true)
		})
	}
}
