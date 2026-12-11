# Read after write

Terraform saves what the provider returns from an apply and compares it with the next read. This
chapter lists the writes whose reply cannot fill the state, and where the state comes from instead:
a read back, the request and its headers, or the reply with one field corrected. It ends with the
writes that need a read first.


## Where the state comes from

Terraform checks the state an apply saves against the plan: a configured value that differs fails
the apply with "Provider produced inconsistent result after apply". The next plan starts with a
read, and a state that differs from what that read returns shows a change nobody made, plan after
plan.

The state an apply saves therefore has to equal what a later read of the object returns. A reply
that is the object, as a read returns it, serves directly. Any other reply is replaced by a read.

![A write whose reply cannot fill the state](read-after-write-refresh.d2.svg)


## Read back after the write

| Resource | Write | The reply |
|----------|-------|-----------|
| `aria_subscription` | `POST` on create and update | Not decoded |
| `aria_catalog_item_icon` | `PATCH` on create and update | Not decoded |
| `aria_orchestrator_action` | `PUT` on update | Not decoded; the create's reply is the object |
| `aria_orchestrator_category` | `PUT` on update | Not decoded; the create's reply is the object |
| `aria_custom_form` | `POST`, an upsert | Holds the identifier the endpoint kept, which may differ from the one sent |
| `aria_custom_naming` | `POST` on create | Identifier, name and description, without projects, templates and counters |
| `aria_cloud_template_v1` | `POST` on create | Used for the identifier only |
| `aria_icon` | `POST`, multipart | 201, the identifier in the `Location` header only |
| `aria_orchestrator_workflow` | `POST` create, `POST` version | Identifier, name, category; then the version only |
| `aria_secret` | `POST` create, `PATCH` update | Wrong: the creation time rounded to the millisecond, `orgScoped` missing after a `PATCH` |

* **`aria_custom_form`** reads the form back at the identifier of the reply. A form that cannot be
  read back fails the apply with an error, because Terraform requires a state from a create.
* **`aria_icon`** reads the icon back to compute `content_hash`, the SHA-256 of the returned
  content.
* **`aria_orchestrator_workflow`** reads its content, then its forms: two `GET` after two writes.
* **`aria_secret`** keeps the read and never the reply. The reply's time would differ from the next
  read's, and the provider would take the difference for a change made outside of Terraform (see
  [Write-only values](write-only.md)).


## No body: the state from the request and the headers

| Resource | Reply on update | The state |
|----------|-----------------|-----------|
| `aria_orchestrator_configuration` | 204, no body | The body sent, the version from `x-vro-changeset-sha`, `saved_at` from the audit log |
| `aria_orchestrator_environment` | 202, accepted | The reply and the version header, then the wait (`wait_up_to_date`) |
| `aria_catalog_source` | 201, import started | The reply, then the wait (`wait_imported`) |

![An Orchestrator configuration update](read-after-write-no-body.d2.svg)

The update of a configuration or an environment sends, in `x-vro-changeset-sha`, the version stored
in the state: the version the update is based on.


## The reply, with one field corrected

The generic resources (`aria_abx_action`, `aria_abx_constant`, `aria_property_group`,
`aria_policy`, `aria_orchestrator_task`, `aria_orchestrator_environment_repository`) and `aria_tag`,
`aria_project`, `aria_terraform_version`, `aria_abx_sensitive_constant` and `aria_custom_resource`
save the reply of the write. Where one field of the reply is wrong, that field alone is corrected:

| Resource | Field | The reply | The state keeps |
|----------|-------|-----------|-----------------|
| `aria_orchestrator_task` | `input_parameters[*].description` | Always empty | The plan's, or the prior state's |
| `aria_resource_action` | `input_bindings`, when not configured | Missing | Null |
| `aria_terraform_version` | `username` | Missing at times | The configuration's |
| `aria_abx_sensitive_constant` | `value` | Masked (`*****`) | The configuration's |
| `aria_orchestrator_environment_repository` | `system_credentials` | Not returned | The configuration's |

On `terraform import` no plan and no prior state exist: those fields stay empty, and the acceptance
tests list them in `ImportStateVerifyIgnore`.


## Read before the write

Some writes need the object as the platform holds it before they can be built:

| Resource | Reads | To |
|----------|-------|----|
| `aria_custom_resource` (update) | The custom resource | Post `additionalActions` unchanged |
| `aria_resource_action` on a custom resource | The custom resource | Append, replace or remove its entry (see [Relations and locks](relations-and-locks.md)) |
| `aria_custom_form` (create) | The form of the source, by source and type | Update the existing form instead of creating a second one |
| `aria_catalog_source_import` (create) | The catalog source | Post it back unchanged, which imports it |
| `aria_secret` | The projects assigned: read back after the create, from the state on update | Compute the projects to assign and to unassign |


## References

* Terraform Plugin Framework,
  [resource Create](https://developer.hashicorp.com/terraform/plugin/framework/resources/create)
  and [Read](https://developer.hashicorp.com/terraform/plugin/framework/resources/read).
* HTTP, the `Location` header: [RFC 9110, 10.2.2](https://www.rfc-editor.org/rfc/rfc9110#section-10.2.2).
