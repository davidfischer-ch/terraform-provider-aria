# Write-only values

The platform accepts some values and never returns them: secrets, passwords, secure strings. This
chapter covers how they stay out of the plan and the state, how a change to one still plans an
update, and how a write made outside of Terraform is detected.


## A secret the plan never shows

Three resources write a secret the platform never returns: it is masked, encrypted, or left out of
every read. The provider declares those attributes write-only (Terraform 1.11 or later): Terraform
passes the configured value to the apply, and never stores it in the plan or the state.

A write-only attribute never differs between two plans. Changing the value in the configuration
alone therefore plans nothing. The provider stores a SHA-256 checksum of the value it last wrote,
and its `ModifyPlan` compares the configured value with that checksum. On a difference, it marks as
unknown the attributes an update changes: the plan becomes an update, and the apply writes the
value.

![Plan a write-only value](plan-a-write-only-value.archimate.svg)

| Resource | Write-only | Checksum | Marked unknown on a change |
|----------|------------|----------|----------------------------|
| `aria_secret` | `value` | `value_checksum` | `value_checksum`, `updated_at`, `updated_by` |
| `aria_terraform_version` | `password` | `password_checksum` | `password_checksum`, `updated_at`, `updated_by` |
| `aria_orchestrator_configuration` | Secure string attributes | `secure_string_checksums`, keyed by attribute name, `name[i]` for an array element | `secure_string_checksums`, `version_id`, `saved_at` |

* **An unknown value** (computed from a resource not applied yet) counts as a change.
* **A missing checksum** counts as a change: after an import, the value written by somebody else
  cannot be compared, and the next apply writes the configured one.
* **No password and no checksum** is no change, for `aria_terraform_version`.
* **On create and on destroy** `ModifyPlan` returns early: everything is unknown on create, and
  nothing is written on destroy.

Why: a checksum of a short or guessable value can be brute-forced from the state. The attribute
descriptions carry that warning.


## A write made outside of Terraform

A secret changed in the platform's console keeps the same checksum in the state, and the next plan
proposes nothing. Each resource detects such a write from a date the platform does return, compared
with the one stored after its own last write:

| Resource                          | Compared                                                   |
|-----------------------------------|------------------------------------------------------------|
| `aria_secret`                     | `updated_at`, as read after the provider's last write      |
| `aria_terraform_version`          | `updated_at`, as read after the provider's last write      |
| `aria_orchestrator_configuration` | `saved_at`: the newest event of the Orchestrator audit log |

On a difference, the read drops the checksum and logs a warning. The next plan then counts a change
(missing checksum) and proposes to write the configured value over the outside one.

![Detect a write outside of Terraform](detect-a-write-outside-of-terraform.archimate.svg)

* **The date stored comes from a read**, never from a write's reply: the reply of a secret's write
  rounds its time (see [Read after write](read-after-write.md)), and the difference would count as
  an outside write on every refresh.
* **The audit log holds times to the millisecond, in UTC**: two saves within one second stay
  ordered.
* **An audit log absent (404) or forbidden (403)** holds no event; `saved_at` keeps its stored
  value.
* **A first date** (new resource, import, an upgrade from a provider version without it) is stored
  without counting as an outside write.


## A body built from three sources

The plan holds a write-only attribute as null. The body of a write takes:

* the write-only values from the configuration (`req.Config`);
* every other attribute from the plan, which holds the defaults and the values Terraform computed;
* for `aria_secret`, the projects to assign and to unassign, computed from the projects the platform
  holds.


## References

* Terraform,
  [write-only arguments](https://developer.hashicorp.com/terraform/plugin/framework/resources/write-only-arguments).
* Terraform Plugin Framework,
  [plan modification](https://developer.hashicorp.com/terraform/plugin/framework/resources/plan-modification).
