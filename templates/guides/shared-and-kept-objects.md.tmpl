---
page_title: "Shared and kept objects"
---

# Shared and kept objects

Terraform assumes that a resource owns its object, and destroys the object with the resource. Icons
and tags break that assumption: the platform stores one icon per content, whoever uploads it, and a
tag often serves objects outside the configuration declaring it. This guide covers the attributes
that keep such an object on destroy, or force its deletion.


## Icons are shared by content

Uploading a file whose content already exists returns the existing icon. Two `aria_icon`
declaring the same file, in one configuration or in two, hold the same `id`. Destroying either one
deletes the icon of both: the other resource leaves the state on its next refresh, and every
catalog item using the icon loses it.

```terraform
resource "aria_icon" "company_logo" {
  path            = "${path.module}/icons/company.svg"
  keep_on_destroy = true
}
```

* **`keep_on_destroy = true`** destroys the resource without deleting the icon. Set it on any icon
  another configuration may upload too.
* **`path`** cannot change in place: a new file replaces the icon.
* **SVG files** are uploaded as `image/svg+xml`, from the extension.
* **`aria_catalog_item_icon`** destroyed leaves the catalog item with the icon it has: the
  platform offers no way to remove it.


## Tags used beyond the configuration

| Attribute | Default | On destroy |
|-----------|---------|------------|
| `keep_on_destroy` | `false` | `true`: the tag stays on the platform |
| `force_delete` | `false` | `true`: the tag is deleted even while assigned (`?ignoreUsage=true`) |

An import sets both attributes to `false`: the platform stores neither.

More on the mechanism: [Icons and tags](https://davidfischer-ch.github.io/terraform-provider-aria/icons-and-tags/).
