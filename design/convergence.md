# Convergence: retries and waits

Terraform expects each operation to end with the platform in the state it asked for: an object the
resources depending on it can use, or no object at all. The platform answers some requests before
the work is done, and refuses others while a dependency remains. This chapter covers the
synchronous waits that bridge both: the retried delete, the waits on asynchronous work, and a
resource that stands for an action.


## Delete: retry on conflict, then poll until 404

Terraform destroys in the reverse order of the dependencies a configuration declares. The platform
tracks dependencies of its own: an Orchestrator action called by a workflow, a project still
holding objects. A `DELETE` answers 409 Conflict while one of them exists. When the
dependent object is destroyed in the same apply, in parallel, the conflict clears within seconds.

An accepted `DELETE` does not guarantee that the next `GET` answers 404. The provider reports a
resource destroyed once a `GET` of it does.

`DeleteIt`, shared by every resource, handles both:

![The states of a delete](delete-retry.d2.svg)

| Step                       | Bound                                                |
|----------------------------|------------------------------------------------------|
| `DELETE` on 409            | Sent again every 3 s, 60 attempts at most (3 min)    |
| `DELETE` accepted          | 200 or 204                                           |
| Poll after acceptance      | 5 `GET`, after 0, 1, 2, 3 and 4 s (10 s), until 404  |
| Still served after 5 polls | `DELETE` sent again, counted against the 60 attempts |
| Model without a read path  | Deleted on acceptance, no poll                       |
| Any other status           | Error, with the reply's body                         |

* **`force_delete`** on `aria_orchestrator_action` and `aria_orchestrator_workflow` appends
  `?force=true`: Orchestrator deletes the object whatever still references it.
* **`force_delete`** on `aria_tag` appends `?ignoreUsage=true`, deleting a tag still assigned.


## Waits: return a usable object

Terraform starts a resource as soon as the create or the update of every resource it references
returns. That return is the only signal the protocol carries: it has no "accepted, still building".
A provider therefore returns once the object can be used, not once the platform accepts the
request. Every major provider works this way. The AWS provider returns an `aws_instance` once EC2
reports it `running`, not when `RunInstances` answers; the Terraform Plugin SDKv2 ships the polling
loop as `retry.StateChangeConf`, and resources expose a `timeouts` block to bound it. A chain of
resources (an instance, then the volume attached to it, then the DNS record pointing at it) then
applies in one pass, each link starting on an object that is ready.

Three resources of this provider hand the platform work that ends after the reply, each consumed
by others in the same apply:

| Resource | The platform, after the reply | Consumed by |
|----------|-------------------------------|-------------|
| `aria_catalog_source`, `aria_catalog_source_import` | Imports the catalog items of the source | `aria_catalog_item_icon`, `aria_custom_form` on an imported item |
| `aria_orchestrator_workflow` | Imports the workflow into the service broker | `aria_resource_action` running the workflow |
| `aria_orchestrator_environment` | Builds the environment, installing its dependencies | `aria_orchestrator_action` with its `environment_id` |

Each waits by default, and the wait can be switched off:

| Resource | Attribute (default `true`) | Polls | Every | At most | Done when |
|----------|----------------------------|-------|-------|---------|-----------|
| `aria_catalog_source`, `aria_catalog_source_import` | `wait_imported` | 30 | 30 s | 15 min | The last import has completed |
| `aria_orchestrator_workflow` | `wait_imported` | 30 | 30 s | 15 min | `vro/workflows/<id>` answers 200 |
| `aria_orchestrator_environment` | `wait_up_to_date` | 60 | 10 s | 10 min | `status` is `UP_TO_DATE` |

The loop is the pattern of `StateChangeConf`, written per resource:

| Part | `StateChangeConf` | This provider |
|------|-------------------|---------------|
| Refresh | A function reading the object | `ReadIt`, on the gateway path for a workflow |
| Pending, target | Lists of states | Catalog: import running, then completed; workflow: 404, then 200; environment: any status, then `UP_TO_DATE` |
| Interval | From 100 ms, doubled up to 10 s, or fixed | Fixed; the first check runs one interval after the write |
| Bound | `Timeout`, from the resource's `timeouts` block | A number of polls, fixed in the code |
| Cancellation | Watches the context | Not watched: the loop runs to a result or its bound |
| Object gone | `NotFoundChecks` | Error at once, except for a workflow not imported yet |

* **The state is saved before the wait.** A wait that fails or times out after a create leaves the
  object in the state, marked tainted by Terraform, and the next apply replaces it. After an update,
  the object stays in the state as written.
* **Catalog import errors** are reported once the import ends, all of them in one diagnostic. One
  error is retried instead: `Error downloading catalog item` is repaired by the next refresh of the
  integration, and the provider posts the source again, which triggers a new import, then keeps
  polling.
* **Workflow import** fills `integration` from the gateway's reply. `integration` is null when
  `wait_imported` is false, and holds a known value even when the wait fails, because the state is
  saved with the error.
* **Environment timeout** reports the status the environment is stuck in, its validation message
  and the identifier of the execution that installs its dependencies: the handle to the install
  logs in Orchestrator. A slow build and a failing one differ by those three values.
* **Import of an environment** sets `wait_up_to_date` to `true`.
* **The delete applies the same pattern** with 404 as its target (see above).
* **Without the wait**, the resource returns on acceptance. A configuration whose consumers live in
  another configuration, applied later, saves the minutes.

![A catalog source written with wait_imported](catalog-source-import.d2.svg)


## A resource that stands for an action

Terraform has resources, not actions. `aria_catalog_source_import` turns "import this catalog source
now" into a resource:

| Operation | Effect                                                                  |
|-----------|-------------------------------------------------------------------------|
| Create    | Reads the source, posts it back unchanged, which imports it, then waits |
| Read      | Removes the resource from the state once its source is gone             |
| Update    | Changes `wait_imported` only, used by the next import                   |
| Delete    | Sends nothing: the source and its items stay                            |

Creating it imports the source; replacing it imports the source again.


## References

* Terraform Plugin SDKv2,
  [retries and customizable timeouts](https://developer.hashicorp.com/terraform/plugin/sdkv2/resources/retries-and-customizable-timeouts),
  and [`retry.StateChangeConf`](https://pkg.go.dev/github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry).
* Terraform Plugin Framework,
  [timeouts](https://developer.hashicorp.com/terraform/plugin/framework/resources/timeouts).
* AWS provider, [`aws_instance` timeouts](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/instance#timeouts).
* HTTP semantics, [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110): 409 Conflict (15.5.10),
  202 Accepted (15.3.3), 204 No Content (15.3.5).
