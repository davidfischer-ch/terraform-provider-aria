data "aria_deployment_resource_types" "all" {}

output "composable_resource_types" {
  value = [for type in data.aria_deployment_resource_types.all.items : type.name if type.composable]
}
