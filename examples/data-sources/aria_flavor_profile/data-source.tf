data "aria_flavor_profile" "region" {
  region_id = "2c7bc2c8-0d2c-4eb7-9c8f-f2d7bd3a5b13"
}

output "flavors" {
  value = data.aria_flavor_profile.region.flavor_mappings
}

