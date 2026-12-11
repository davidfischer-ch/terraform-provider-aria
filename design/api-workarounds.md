# API workarounds

A Terraform resource needs a create that returns the object, an update that writes what the plan
says, and a read that returns what was written. This chapter lists, endpoint by endpoint, where the
platform departs from that contract and the technique the provider uses: a section per endpoint
with more than one departure, then a table for the others.


## Secrets: one endpoint, six departures

`platform/api/secrets` holds the secrets of an organization, scoped to the organization or to a set
of projects. Each of its departures has its own technique:

| The endpoint | Technique |
|--------------|-----------|
| Never returns the value, masked as `********` | Write-only `value`, tracked by `value_checksum` (see [Write-only values](write-only.md)) |
| Updates with `PATCH` only, and a `PATCH` ignores `projectIds` | Send the delta: `projectIdsToAdd` and `projectIdsToRemove`, from the projects the platform holds |
| Drops `orgScoped` from a secret when a `PATCH` leaves it out | Send every field on every update |
| Unassigns every project of a secret scoped to the organization | Reject `project_ids` with `org_scoped` in `ValidateConfig`; send no delta when `orgScoped` |
| Replies to a write with a creation time rounded to the millisecond, and without `orgScoped` after a `PATCH` | Read the secret back after every write (see [Read after write](read-after-write.md)) |
| Ignores `orgScoped` and `projectIds` on creation | Send the projects as a delta on the create too, read back, then `PATCH` the scope left out |

![A secret created with two projects, then moved to a third](secret-write.d2.svg)

Why `ValidateConfig`: the platform unassigns the projects of an organization-scoped secret, and a
configuration declaring both would propose to assign them again on every plan.


## Orchestrator tasks: the lifecycle state

`vco/api/tasks` treats the `state` of a task as a lifecycle transition rather than a field:

| The endpoint | Technique |
|--------------|-----------|
| Accepts only `pending` on creation: rejects `scheduled` with 400, turns `suspended` into `pending` silently | Create as `pending`, save the state, then suspend with an update |
| Answers 409 "Cannot resume task" to a transition to the current state | Send `state` only when the plan changes it (`omitempty`) |
| Returns every input parameter's description empty | Keep the description of the plan or the prior state |

![An Orchestrator task planned as suspended](orchestrator-task-suspended.d2.svg)

The state is saved between the create and the suspend. A suspend that fails leaves the task in the
state, tainted, and the next apply reconciles it. A drift of `state` made outside of Terraform still
differs from the plan after the read, and the update sends it.


## Everything else

| Resource | The endpoint | Technique |
|----------|--------------|-----------|
| `aria_custom_resource`, `aria_subscription`, `aria_custom_naming`, `aria_custom_form` | Updates by a `POST` (or `PUT`) on the collection, with the identifier in the body | The update path is the create path |
| `aria_custom_form` | Has no create: a `POST` is an upsert, and may keep an identifier other than the one sent | Fetch by source and type first, generate an identifier when none exists, adopt the one of the reply |
| `aria_custom_naming` templates | Accepts each template's attributes once | On a change of any attribute, send the template without identifier and counters: the platform replaces it |
| `aria_orchestrator_workflow` | Creates a workflow in two calls: the workflow, then its first version with the content | Save the state after the first call, then post the version |
| `aria_orchestrator_environment` | Builds the environment asynchronously, answers 202 to an update | `wait_up_to_date` (see [Convergence](convergence.md)) |
| `aria_orchestrator_configuration` | Answers 204 without body to an update | State from the request, the version header and the audit log (see [Read after write](read-after-write.md)) |
| `aria_catalog_source` | Fails an import with "Error downloading catalog item" until the integration refreshes | Trigger the import again while waiting (see [Convergence](convergence.md)) |
| `aria_icon` | Fails concurrent creations with 500; rejects an SVG typed `text/xml` | One creation at a time; MIME type from the extension (see [Icons and tags](icons-and-tags.md)) |
| `aria_catalog_item_icon` | Offers no way to remove an icon from an item | The delete sends nothing |
| `aria_tag` | Reads one tag only through the filtered listing, with unreliable totals | Count the entries returned (see [Icons and tags](icons-and-tags.md)) |
| `aria_subscription` | Distinguishes no `projectId` constraint (every project) from an empty one | No constraint reads as an empty set; an empty constraint reads as `<empty list>`, which shows in the next plan; an empty set writes no constraint |
| `aria_abx_constant`, `aria_abx_sensitive_constant` | Store both kinds in one collection (`abx/api/resources/action-secrets`) | One lock key prefix for both, `abx-constant-<id>` |
| `aria_abx_sensitive_constant` | Returns the value masked | Keep the configured value |
| `aria_policy` | Returns times to the nanosecond on create, to the microsecond on read | The acceptance tests ignore `created_at` and `last_updated_at` on import |
| `aria_orchestrator_action`, `aria_orchestrator_workflow` | Refuse a delete while something references the object | `force_delete` appends `?force=true` |
