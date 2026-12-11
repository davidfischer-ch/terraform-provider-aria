# Relations and locks

Terraform manages one resource per object and applies independent resources in parallel. This
chapter covers an object the platform stores only inside another one, how the provider still
exposes it as a resource of its own, and the named locks that keep parallel writes from erasing
each other.


## A sub-object without an endpoint of its own

A custom resource type is one document of the form service
(`form-service/api/custom/resource-types/<id>`). The document holds its four lifecycle runnables
(create, read, update, delete, each an ABX action or a workflow) and an array, `additionalActions`,
of the day-2 actions offered on its deployments. No endpoint writes one day-2 action alone: the only
write is a `POST` of the whole document.

The provider still exposes each day-2 action as its own `aria_resource_action`. A configuration then
declares the custom resource, its ABX actions and its day-2 actions as separate resources, each
depending on what it uses, and Terraform orders them from the references alone.

![What Terraform manages, against what the platform stores](custom-resource-actions.d2.svg)

* `aria_custom_resource` manages every field of the document except `additionalActions`, which its
  model carries outside the Terraform schema (`tfsdk:"-"`).
* `aria_resource_action` with a `resource_id` manages one entry of `additionalActions`, matched by
  the identifier of its runnable. Without a `resource_id` it is a native resource action, with its
  own endpoint (`form-service/api/custom/resource-actions`).

A custom action's create, update and delete are one read-modify-write of the parent document:

1. `GET` the custom resource.
2. Append the action (create), replace the entry with the same runnable (update), or remove it
   (delete).
3. `POST` the whole document.
4. Check the reply: the entry is present after a create or an update, absent after a delete.

| Operation      | Fails when                                                     |
|----------------|----------------------------------------------------------------|
| Create         | The runnable is already registered on the custom resource      |
| Create, update | The action's `status` differs from the custom resource's       |
| Update         | No entry holds the runnable                                    |
| Any            | The custom resource does not exist, or the reply contradicts 4 |

A delete whose entry is already gone sends nothing.


## One lock per custom resource

Terraform applies independent resources in parallel, ten at a time by default (`-parallelism`). Two
day-2 actions of one custom resource are independent in the graph. Without a lock, both read the
same document, each appends its own entry, and the second `POST` erases the entry of the first: a
lost update.

The provider serializes every writer of the document on one named lock:

* A custom action's lock key is its custom resource's key, `custom-resource-<id>`.
* The custom resource's update takes the same lock, reads the document, and copies the
  `additionalActions` it read into the body it posts. An update of the custom resource never erases
  an action, whatever order Terraform picked.

![Two actions and their custom resource, in parallel](resource-actions-in-parallel.d2.svg)

One `terraform apply` creates, updates or deletes a custom resource and any number of its actions,
in any order and with any parallelism, without a second pass and without `depends_on` between the
actions.


## The named locks

`RWMutexKV` is a map from a key to a `sync.RWMutex`, created on first use and shared by every
resource of the provider process. A read takes the lock shared; a create, an update or a delete
takes it exclusive. It is the read-write variant of the `helper/mutexkv` package of the Terraform
Plugin SDKv2.

The lock lives in one provider process. Two `terraform apply` running at once, or another client of
the platform, are not serialized.

Every model declares a key (`LockKey()`). These resources take it:

| Resource | Key | Exclusive on | Shared on |
|----------|-----|--------------|-----------|
| `aria_custom_resource` | `custom-resource-<id>` | Update, delete | Read |
| `aria_resource_action`, custom resource | `custom-resource-<resource_id>` | Create, update, delete | Read |
| `aria_resource_action`, native | `resource-actions-<id>` | Create, update, delete | Read |
| `aria_icon` | `icon-<id>`, `icon-` before the ID | Create, delete | Read |
| `aria_orchestrator_action` | `orchestrator-action`, one for all | Create, update | Read |
| `aria_secret` | `secret-<id>` | Update, delete |  |

* **`icon-` on create**: the identifier does not exist before the create returns, and every icon
  creation shares the key `icon-`. Icon creations run one at a time.
  Why: concurrent creations of the same content fail with 500 (see
  [Icons and tags](icons-and-tags.md)).
* **`orchestrator-action` for every action**: Orchestrator deadlocks on concurrent writes of
  actions, and the provider writes them one at a time.
* **No lock on an Orchestrator action delete**: a delete that answers 409 because another action
  still depends on it is retried (see [Convergence](convergence.md)), and the other delete has to
  run meanwhile.

The other resources declare a key and take no lock.


## References

* Terraform, [`-parallelism`](https://developer.hashicorp.com/terraform/cli/commands/apply).
* Go, [`sync.RWMutex`](https://pkg.go.dev/sync#RWMutex).
* Terraform Plugin SDKv2, removal of
  [`helper/mutexkv`](https://developer.hashicorp.com/terraform/plugin/sdkv2/guides/v2-upgrade-guide#removal-of-helper-mutexkv-package).
