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
