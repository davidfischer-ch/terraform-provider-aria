data "aria_catalog_types" "all" {}

output "catalog_item_types" {
  value = { for type in data.aria_catalog_types.all.items : type.id => type.name }
}
