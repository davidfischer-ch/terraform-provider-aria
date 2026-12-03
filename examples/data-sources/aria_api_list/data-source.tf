# Any listing of the platform, here the network profiles named like an environment
data "aria_api_list" "network_profiles" {
  path = "/iaas/api/network-profiles"
  sort = ["name,ASC"]
  query = {
    "$filter" = ["startswith(name, 'PROD-')"]
  }
}

output "network_profile_names" {
  value = [for profile in data.aria_api_list.network_profiles.items : profile.name]
}

# Orchestrator listings are recognized as such, extra arguments are forwarded
data "aria_api_list" "workflows" {
  path = "/vco/api/workflows"
  query = {
    conditions = ["name=Create a VM"]
  }
}

# A service the provider does not know requires its API version
data "aria_api_list" "custom" {
  path        = "/my-service/api/things"
  api_version = ""
}
