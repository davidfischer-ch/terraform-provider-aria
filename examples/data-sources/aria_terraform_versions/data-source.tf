data "aria_terraform_versions" "all" {}

output "terraform_versions" {
  value = { for version in data.aria_terraform_versions.all.items : version.version => version.id }
}
