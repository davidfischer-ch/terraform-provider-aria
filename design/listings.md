# Listings

The data sources listing objects (`aria_api_list`, `aria_catalog_types`,
`aria_deployment_resource_types`, `aria_fabric_networks`, `aria_flavor_profile`,
`aria_storage_profiles`, `aria_terraform_versions`) and the import of `aria_terraform_version` by
version share one walk, `ReadAPIList`. The services of the platform serve listings in three
shapes, with three paging schemes. This chapter covers those shapes, the walk across the pages,
and the decoding of the entries.


## Shapes and paging schemes

| Kind | Served by | Reply | Paging |
|------|-----------|-------|--------|
| Content | Aria Automation services | `{"content": [...], "totalElements": N}` | `page`, `size`, `sort` |
| Content, IaaS | `iaas/api/...` | `{"content": [...], "totalElements": N}` | `$top`, `$skip`, `$orderby` |
| Orchestrator | `vco/...`, `vro/...` | `{"link": [...], "total": N}` | `startIndex`, `maxResult` |

* **Sorting** is given as `property,asc|desc` and converted to `$orderby=property asc|desc` for the
  IaaS API. Orchestrator listings take none.
* **The paging arguments are the walk's.** An extra argument named like one of them fails the walk
  with a configuration error, instead of being overridden silently.
* **Page size** is 100 entries by default.


## The walk

![Walk a listing](walk-a-listing.archimate.svg)

* **The shape is read from the first reply**, from its keys. When it differs from the shape the path
  suggests, the first page is requested again with the right paging. An empty Orchestrator listing
  may omit `link`; the path then decides.
* **The offset is the number of entries received** (`$skip`, `startIndex`), not a page number
  times the page size. The walk stays correct whatever page size the service serves. The content
  kind pages by number (`page`), the only argument it takes.
* **The walk ends** when the announced total is reached, or, without a total, on an empty page.
* **A page equal to the previous one fails the walk**: a service ignoring the paging arguments
  returns the first page again and again, and the walk would never end.
* **Fewer or more entries than announced fail the walk**: the listing changed during the walk, or
  the service announces more than it serves.
* **The path stays on the platform.** A path with a scheme or a host fails the walk: the access
  token is for the platform only.
* **The API version** is the one of the service serving the path. `aria_api_list` takes an
  `api_version` for a path no known service serves, an empty string requesting none.


## Decoding entries

`aria_api_list` returns each entry as a Terraform value, decoded the way Terraform's `jsondecode`
does: objects become objects, arrays become tuples, nulls stay untyped. The JSON is decoded with
`UseNumber`, which keeps a 64-bit integer exact instead of rounding it through a float.

The typed data sources decode each entry into their API model (`DecodeAPIListItems`), and select
the entries of a region from the link each entry holds to it (`/iaas/api/regions/<id>`).


## References

* OData, [system query options](https://docs.oasis-open.org/odata/odata/v4.01/odata-v4.01-part2-url-conventions.html)
  (`$top`, `$skip`, `$orderby`).
* Terraform, [`jsondecode`](https://developer.hashicorp.com/terraform/language/functions/jsondecode).
