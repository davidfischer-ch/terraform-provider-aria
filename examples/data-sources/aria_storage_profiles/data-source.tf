data "aria_storage_profiles" "region" {
  region_id = "2c7bc2c8-0d2c-4eb7-9c8f-f2d7bd3a5b13"
}

output "storage_profiles" {
  value = [for profile in data.aria_storage_profiles.region.items : profile.name]
}
