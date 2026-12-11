---
page_title: "Custom resources and their day-2 actions"
---

# Custom resources and their day-2 actions

A custom resource type and its day-2 actions are one object on the platform: the actions live in an
array of the custom resource. This provider exposes each day-2 action as its own
`aria_resource_action`. This guide covers how to declare them, and what the provider guarantees
when several change in one apply.


## Declare each action as a resource

An `aria_resource_action` with a `resource_id` is a day-2 action of that custom resource. Take
its `resource_id`, `resource_type`, `project_id` and `status` from the custom resource:

```terraform
resource "aria_custom_resource" "redis" {
  display_name  = "Redis"
  description   = "Manage an instance of a Redis database."
  resource_type = "Custom.Redis"
  schema_type   = "ABX_USER_DEFINED"
  status        = "RELEASED"
  project_id    = var.project_id
  properties    = {}

  # One ABX action per lifecycle operation, see the aria_custom_resource example
  create = local.runnables.create
  read   = local.runnables.read
  update = local.runnables.update
  delete = local.runnables.delete
}

# Day-2 actions: one resource each, written into the custom resource by the provider
resource "aria_resource_action" "redis_backup" {
  name          = "backup"
  display_name  = "Backup data"
  description   = aria_abx_action.redis_backup.description
  status        = aria_custom_resource.redis.status
  resource_id   = aria_custom_resource.redis.id
  resource_type = aria_custom_resource.redis.resource_type
  project_id    = aria_custom_resource.redis.project_id
  runnable_item = {
    id                = aria_abx_action.redis_backup.id
    name              = aria_abx_action.redis_backup.name
    project_id        = aria_abx_action.redis_backup.project_id
    type              = "abx.action"
    input_parameters  = []
    output_parameters = []
  }
}

resource "aria_resource_action" "redis_restore" {
  name          = "restore"
  display_name  = "Restore data"
  description   = aria_abx_action.redis_restore.description
  status        = aria_custom_resource.redis.status
  resource_id   = aria_custom_resource.redis.id
  resource_type = aria_custom_resource.redis.resource_type
  project_id    = aria_custom_resource.redis.project_id
  runnable_item = {
    id                = aria_abx_action.redis_restore.id
    name              = aria_abx_action.redis_restore.name
    project_id        = aria_abx_action.redis_restore.project_id
    type              = "abx.action"
    input_parameters  = []
    output_parameters = []
  }
}
```

* **`status`** must equal the custom resource's: the provider rejects an action whose status
  differs.
* **One action per runnable.** A second action with the same ABX action or workflow on the same
  custom resource fails the create.
* **Without a `resource_id`** the action is a resource action on a platform type
  (`Cloud.vSphere.Machine`, `Deployment`...), with an endpoint of its own.


## Any change in one apply

Every create, update and delete of an action, and every update of the custom resource, rewrites
the custom resource on the platform. The provider serializes them on one lock per custom resource,
and an update of the custom resource keeps the actions the platform holds. One `terraform apply`
therefore applies any mix of changes to a custom resource and its actions, at any `-parallelism`:

* no `depends_on` between actions;
* no second apply to converge;
* an action deleted whose entry is already gone is not an error.

-> **Note** The lock lives in one Terraform process. Two applies of different configurations
writing the actions of one custom resource at the same time are not serialized: keep the actions of
a custom resource in the configuration declaring it.

More on the mechanism: [Relations and locks](https://davidfischer-ch.github.io/terraform-provider-aria/relations-and-locks/).
