# Icons and tags

Icons and tags break the rule of one resource per object. The platform shares one icon between
every resource uploading the same content, and a tag often serves objects beyond the configuration
declaring it. This chapter covers the deduplication, `keep_on_destroy`, `force_delete`, and the
assignment of an icon to a catalog item.


## One icon, several resources

The icon service stores an icon once per content: uploading a file whose content already exists
returns the identifier of the existing icon. Two `aria_icon` declaring the same file, in one
configuration or in two, hold the same identifier, and catalog items reference that one icon.

![Two aria_icon declaring the same file](icon-sharing.d2.svg)

Destroying either resource deletes the icon of all of them: the other resource then reads a 404 and
leaves the state, and every catalog item using the icon loses it. `keep_on_destroy = true` makes the
destroy of a resource send nothing: the resource leaves the state, and the icon stays.

![Destroy an icon or a tag](destroy-an-icon-or-a-tag.archimate.svg)

| Attribute | Behaviour |
|-----------|-----------|
| `path` | Replaces the icon on a change; read from disk, uploaded as `multipart/form-data` |
| `content_hash` | SHA-256 of the content a `GET` returns, not of the local file |
| `keep_on_destroy` | `false` by default; the only attribute an update changes, in the state alone |

* **MIME type from the extension.** Go's content sniffing has no SVG rule and types an SVG as
  `text/xml`, which the icon service rejects with "file must contain valid MIME type". The provider
  derives the type from the file's extension and sets it on the multipart part.
* **One creation at a time.** Concurrent creations of the same content fail with 500. Every
  creation takes the lock `icon-`, deletions take `icon-<id>` (see
  [Relations and locks](relations-and-locks.md)).
* **`content_hash` keeps its state value in the plan** (`UseStateForUnknown`): the content changes
  only through a replacement, and a change of `keep_on_destroy` alone plans no "known after apply".
* **The logs hold `<THE ICON>`** in place of the body of an icon `GET`.


## Assigning an icon to a catalog item

`aria_catalog_item_icon` sets the `iconId` of a catalog item (`PATCH catalog/api/admin/items/<id>`)
and reads the item back. Its delete sends nothing: the catalog item keeps the icon it has.


## Tags that outlive the configuration

`aria_tag` has the same `keep_on_destroy`, for a tag that other objects or other configurations
use. `force_delete` appends `?ignoreUsage=true` to the `DELETE`, which bypasses the check of the
tag's references.

| Attribute         | Default | On destroy                            |
|-------------------|---------|---------------------------------------|
| `keep_on_destroy` | `false` | `true`: no request, the tag stays     |
| `force_delete`    | `false` | `true`: `DELETE ...?ignoreUsage=true` |

An import sets both to `false`, their default: the platform stores neither.

A tag is read through the listing, filtered on its identifier (`$filter=id eq <id>`, `$top=2`).
The read counts the entries returned and ignores the announced totals: none removes the resource
from the state, two or more fail the read, which shows a filter the endpoint did not apply.
