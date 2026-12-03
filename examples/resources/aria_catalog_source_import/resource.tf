# main.tf

# Import the cloud templates of the project again whenever this one gets a new version, to keep
# its catalog item up to date.
resource "aria_catalog_source_import" "blueprints" {
  source_id = aria_catalog_source.blueprints.id

  triggers = {
    blueprint_version_id = vra_blueprint_version.latest.id
  }
}
