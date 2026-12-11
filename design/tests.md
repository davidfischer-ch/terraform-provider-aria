# Tests

The provider is tested in four layers, from a fake API in process to a live Aria instance. This
chapter covers what each layer proves and how it is built. The commands that run each layer are in
the [README](https://github.com/davidfischer-ch/terraform-provider-aria#developing-the-provider).

![Test layers](test-layers.archimate.svg)

| Layer | Runs against | Proves |
|-------|--------------|--------|
| Unit tests | A fake API, an `httptest` server in process | The requests a resource sends, and the state it saves from a reply |
| Acceptance tests | A live Aria instance | The platform behaves as the provider expects |
| Fixtures | A live Aria instance, through `tests/setup` | The objects every acceptance run needs exist |
| Cleanup | A live Aria instance | Nothing an interrupted run created stays |


## Unit tests against a fake API

The departures of the platform are pinned by unit tests: each drives the real resource operation
against a fake API that reproduces the departure, and checks the request and the state.

| Behaviour | Test file |
|-----------|-----------|
| Task created `pending` then suspended; `state` sent only on change | `orchestrator_task_resource_create_unit_test.go`, `..._update_unit_test.go` |
| Form identifier adopted from the reply; error when unreadable | `custom_form_resource_unit_test.go` |
| `input_bindings` omitted when unknown, null when missing | `resource_action_resource_unit_test.go` |
| Secure strings: checksums, outside writes from the audit log | `orchestrator_configuration_resource_unit_test.go`, `orchestrator_audit_log_model_unit_test.go` |
| Secret value changes, projects delta, organization scope | `secret_resource_unit_test.go` |
| Create, read, update, delete requests; delete polled until 404 | `utils_client_core_crud_unit_test.go` |
| Routing between the two hosts, API versions | `utils_client_core_routing_unit_test.go` |
| Both token exchanges | `utils_client_core_auth_unit_test.go` |
| Redaction of the logs | `utils_client_core_redact_unit_test.go` |
| Listing shapes, paging, totals, equal pages, refused arguments | `api_list_data_source_unit_test.go`, `utils_fake_platform_unit_test.go` |
| Named locks | `utils_sync_unit_test.go` |
| Icon MIME type from the extension | `icon_resource_unit_test.go` |

* **`newFakeAPI`** starts an `httptest` server running one handler and closes it when the test ends.
* **`newTestClient`** builds a client on that server with an access token already set: no token
  exchange runs.
* **`writeJSONStatus`** sets `Content-Type` before `WriteHeader`. A header set after `WriteHeader`
  is ignored, and resty then skips decoding the body.


## Acceptance tests and their fixtures

Each acceptance test applies configurations step by step against the instance, checks the state,
imports the resource and compares the imported state with the applied one, then destroys
everything. A step fails when the plan after its apply is not empty: a perpetual diff is a failure.

Some objects take minutes to build or depend on the instance: a project, an ABX action, a catalog
item, an Orchestrator environment, a workflow imported into the service broker. `tests/setup`
creates them once, with Terraform, and writes their identifiers as `TF_VAR_test_*` variables to
`tests/setup/env.sh`. The workflow's import, up to fifteen minutes, runs once for the whole suite
instead of once per test.

* **Write-only attributes** need Terraform 1.11 or later; the tests using them are skipped below
  (`tfversion.SkipBelow`).
* **An import cannot recover** what the platform never returns. Those attributes are listed in
  `ImportStateVerifyIgnore`:

| Attribute                                      | Why the import differs                        |
|------------------------------------------------|-----------------------------------------------|
| `value`, `password`                            | Write-only                                    |
| `value_checksum`, `secure_string_checksums`    | No value to compute them from                 |
| `force_delete`, `wait_imported`                | Provider settings, not stored by the platform |
| `input_parameters` of a task                   | Descriptions returned empty                   |
| `recurrence_start_date`, `recurrence_end_date` | Another format of the same time on read       |
| `created_at`, `last_updated_at` of a policy    | Nanoseconds on create, microseconds on read   |


## Names and cleanup

Every object a test creates carries a prefix: `ARIA_PROVIDER_TEST` in its name, and
`Custom.AriaProviderTest` in the resource type of a custom resource. An Orchestrator action
carries it in its module (`fqn`), a Terraform version in its description: the version itself has to
be a real release.

The `cleanup` binary lists every kind of object and deletes those carrying the prefix:

* **`-dry-run`** lists what would be deleted, and deletes nothing.
* **`-force`** appends `?force=true` to Orchestrator deletes and `?ignoreUsage=true` to tag deletes.
  Without it, those deletes are skipped.
* **Scoped kinds** (ABX actions, custom forms) take their project and catalog item from the
  `TF_VAR_test_*` variables of the fixtures.


## References

* Terraform Plugin Testing,
  [acceptance tests](https://developer.hashicorp.com/terraform/plugin/testing/acceptance-tests).
* Go, [`net/http/httptest`](https://pkg.go.dev/net/http/httptest).
