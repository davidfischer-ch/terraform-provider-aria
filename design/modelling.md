# Terraform modelling

How the Go code maps a Terraform resource onto an API object: the two models of each object, the
generic resources, the plan modifiers, the state saved between the steps of a create, null against
empty, and the panics marking programming errors.


## Two models per object

Each object has two Go types:

* **The model** (`XxxModel`) holds Terraform values (`types.String`, `types.List`...), tagged
  `tfsdk:"..."`, and is what the plan, the state and the configuration decode into.
* **The API model** (`XxxAPIModel`) holds plain Go values, tagged `json:"..."`, and is what a
  request sends and a reply decodes into.

`ToAPI` converts the model into the API model, `FromAPI` the reverse. Every model implements
`Model`:

| Method         | Returns                                                                       |
|----------------|-------------------------------------------------------------------------------|
| `String()`     | The object as named in diagnostics and logs                                   |
| `LockKey()`    | The key of its named lock (see [Relations and locks](relations-and-locks.md)) |
| `CreatePath()` | The path a create posts to                                                    |
| `ReadPath()`   | The path a read gets; empty when the object cannot be read                    |
| `UpdatePath()` | The path an update writes to                                                  |
| `DeletePath()` | The path a delete sends to, with `?force=true` when forced                    |

The client's `CreateIt`, `ReadIt`, `UpdateIt` and `DeleteIt` take a `Model` and build every request
from those methods.


## Generic resources

A resource whose lifecycle is one request per operation is a `GenericResource` or a
`SimpleGenericResource`, configured instead of written:

| Generic | Model conversions | Resources |
|---------|-------------------|-----------|
| `GenericResource` | `ToAPI(ctx)`, `FromAPI(ctx, raw)`, with diagnostics | `aria_abx_action`, `aria_policy`, `aria_property_group`, `aria_orchestrator_task` |
| `SimpleGenericResource` | `ToAPI()`, `FromAPI(raw)` | `aria_abx_constant`, `aria_orchestrator_environment_repository` |

| Setting | Default | Set by |
|---------|---------|--------|
| `CreateCodes` | `[201]` | `[200]` for ABX actions and constants, `[202]` for Orchestrator tasks |
| `UpdateMethod` | `PUT` | `POST` for policies and Orchestrator tasks |
| `UpdateCodes` | `[200]` | `[201]` for policies, `[202]` for environment repositories |
| `ImportStateSetAttributes` | none | Attributes an import sets to a value, defaults included |

A resource that needs more embeds the generic one and overrides an operation:
`aria_orchestrator_task` overrides `Create` and `Update` (see
[API workarounds](api-workarounds.md)).


## Plan modifiers

| Modifier | Where | Why |
|----------|-------|-----|
| `RequiresReplace` | Immutable attributes: an icon's `path`, a project ID | The endpoint rejects or ignores a change |
| `UseStateForUnknown` | Computed attributes no update changes: identifiers, `content_hash` | The plan shows the known value instead of "known after apply" |
| `UseNonNullStateForUnknown` | `aria_abx_action` flags the platform sets (`system`, `async_deployed`) | Same, except when the state holds null |
| `ModifyPlan` | Resources with write-only values | Propose an update the plan would not show (see [Write-only values](write-only.md)) |

Attributes an update changes (`updated_at`, `updated_by`, a version) carry no `UseStateForUnknown`:
the plan shows them as "known after apply", which is what the apply produces.


## Save the state between steps

A create made of several requests saves the state after the one that creates the object, before the
next. A failure further on leaves the object in the state, tainted, instead of an object on the
platform that Terraform no longer tracks.

| Resource | Saved after | Then |
|----------|-------------|------|
| `aria_orchestrator_workflow` | The workflow's create | The version, the reads, the import wait |
| `aria_orchestrator_task` | The create, as `pending` | The suspend |
| `aria_secret` | The create | The read, then the scope left out |
| `aria_icon` | The upload | The read of the content |
| `aria_catalog_source` | The create or update | The import wait |
| `aria_orchestrator_environment` | The create or update | The wait for `UP_TO_DATE` |


## Null and empty

The platform and Terraform distinguish null from empty in different places:

* **`StringOrNullValue`** stores an empty string of a reply as null, for an optional attribute the
  configuration leaves out.
* **A null array** of an Orchestrator configuration reply decodes as an empty list.
* **`aria_subscription`** maps the absence of a project constraint to an empty set and back (see
  [API workarounds](api-workarounds.md)).


## Intentional panics

A panic marks a path that only a programming error reaches. The first test calling it fails, which
keeps the error out of a release.

| Function | Reached when |
|----------|--------------|
| `GetVersionFromPath` | A path of a service with no API version declared |
| `IconModel.UpdatePath`, `TagModel.UpdatePath` | An update request for an immutable object |
| `ResourceActionModel.CreatePath`, `UpdatePath`, `DeletePath` | A request for a custom resource's action, written through the custom resource |
| `JSONToValue` | A decoded JSON value of a type `encoding/json` never produces |
| `IntegrationDataSourceModel.IntegrationType` | A catalog source type with no integration type declared |


## References

* Terraform Plugin Framework,
  [plan modification](https://developer.hashicorp.com/terraform/plugin/framework/resources/plan-modification).
* Terraform Plugin Framework,
  [import](https://developer.hashicorp.com/terraform/plugin/framework/resources/import).
