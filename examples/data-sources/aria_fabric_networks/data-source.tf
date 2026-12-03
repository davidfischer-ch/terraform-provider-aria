# The networks of a region ...
data "aria_fabric_networks" "region" {
  region_id = "2c7bc2c8-0d2c-4eb7-9c8f-f2d7bd3a5b13"
}

# ... or the ones a profile holds, for instance with the vra provider
data "vra_network_profile" "main" {
  filter = "name eq 'MY-PROFILE'"
}

data "aria_fabric_networks" "profile" {
  ids = data.vra_network_profile.main.fabric_network_ids
}

output "vlans" {
  value = {
    for network in data.aria_fabric_networks.profile.items :
    network.name => one([for tag in network.tags : tag.value if tag.key == "vlan_id"])
  }
}
