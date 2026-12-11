---
page_title: "Waits and retries"
---

# Waits and retries

Some resources of this provider hand the platform work that ends after the reply, and some deletes
are refused while another object still depends on the one deleted. This guide covers how long an
apply waits, how to switch a wait off, and what a delete retries.


## Waits on asynchronous work

A resource returns once the object it manages can be used by the resources referencing it, in the
same apply. Three resources wait for work the platform runs after the reply:

| Resource | Waits for | Attribute (default `true`) | At most |
|----------|-----------|----------------------------|---------|
| `aria_catalog_source`, `aria_catalog_source_import` | The import of the catalog items | `wait_imported` | 15 min, checked every 30 s |
| `aria_orchestrator_workflow` | The import of the workflow into the service broker | `wait_imported` | 15 min, checked every 30 s |
| `aria_orchestrator_environment` | The build of the environment, `UP_TO_DATE` | `wait_up_to_date` | 10 min, checked every 10 s |

* **Keep the wait** when a resource of the same configuration uses the result: an
  `aria_catalog_item_icon` or `aria_custom_form` on an imported item, an `aria_resource_action`
  running the workflow, an `aria_orchestrator_action` running in the environment.
* **Switch it off** when nothing in the same apply uses the result: the resource returns as soon as
  the platform accepts the request.
* **`integration` of a workflow** is filled by the wait, and null without it. An
  `aria_resource_action` taking `endpoint_link` from it needs the wait.
* **A failed or timed out wait** after a create leaves the resource tainted, and the next apply
  replaces it. The error of an environment names its status, its validation message and the
  execution installing its dependencies.
* **The bounds are fixed.** The resources take no `timeouts` block.

-> **Note** A catalog import failing with `Error downloading catalog item` is triggered again
while waiting: the next refresh of the integration repairs it.


## Deletes refused while a dependency exists

Terraform destroys in the reverse order of the references a configuration declares. The platform
tracks dependencies of its own, which Terraform cannot see: an Orchestrator action called from the
script of another, a workflow calling an action. A delete refused with 409 Conflict is sent again
every 3 seconds, 60 times at most (3 minutes): the dependent object, destroyed in the same apply, is
usually gone by then.

| Resource | `force_delete = true` |
|----------|-----------------------|
| `aria_orchestrator_action`, `aria_orchestrator_workflow` | Deletes whatever still references the object (`?force=true`) |
| `aria_tag` | Deletes a tag still assigned, skipping the platform's check of its references (`?ignoreUsage=true`) |

A destroy ends once the object no longer reads, not once the platform accepts the delete.

More on the mechanism: [Convergence](https://davidfischer-ch.github.io/terraform-provider-aria/convergence/).
