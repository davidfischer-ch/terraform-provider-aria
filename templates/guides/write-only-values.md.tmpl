---
page_title: "Write-only values"
---

# Write-only values

Secrets, passwords and secure strings are values the platform accepts and never returns. This
provider declares them write-only: Terraform passes them to the apply, and never stores them in the
plan or the state. This guide covers what that requires, how a change is detected, and what
happens when somebody changes the value outside of Terraform.


## Requirements

Write-only attributes need Terraform 1.11 or later.

| Resource | Write-only | Checksum in the state |
|----------|------------|-----------------------|
| `aria_secret` | `value` | `value_checksum` |
| `aria_terraform_version` | `password` | `password_checksum` |
| `aria_orchestrator_configuration` | `secure_string.value` of an attribute or an array element | `secure_string_checksums` |


## How a change is planned

The state holds a SHA-256 checksum of the value last written. A plan compares the configured value
with it, and proposes an update when they differ.

* **A value computed from a resource not applied yet** counts as a change.
* **No checksum** counts as a change: after an import, the next apply writes the configured value.

!> **Warning** The checksum of a short or guessable value can be brute-forced from the state.
Protect the state as you would the value.


## A change made outside of Terraform

The platform returns no value, but it returns when an object was last written. The provider stores
that date after each of its own writes, and compares it on refresh:

| Resource | Date compared |
|----------|---------------|
| `aria_secret`, `aria_terraform_version` | `updated_at` |
| `aria_orchestrator_configuration` | `saved_at`, the newest event of the Orchestrator audit log |

A later date drops the checksum with a warning, and the next plan proposes to write the configured
value over the one written outside.


## Secrets and their scope

An `aria_secret` is scoped to the organization (`org_scoped = true`) or to the projects of
`project_ids`, not both: the platform unassigns the projects of an organization-scoped secret, and
the provider rejects a configuration declaring both.

More on the mechanism: [Write-only values](https://davidfischer-ch.github.io/terraform-provider-aria/write-only/).
