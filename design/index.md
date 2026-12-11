# Behind the scenes: how the provider meets the Aria APIs

Every resource of the provider maps Terraform's lifecycle (create, read, update, delete, import)
onto one or more endpoints of Aria Automation and Orchestrator. Those endpoints follow no common
contract. One returns the object it wrote, another returns nothing, a third returns a masked or
rounded copy. Some process a request asynchronously, some reject concurrent writes, and some hold
an object only inside another one.

These chapters explain the techniques that keep Terraform's own contract on top of them: one plan,
one apply, and a state equal to what the platform holds. The attribute reference of each resource
is the registry documentation, generated into `docs/` by tfplugindocs. These chapters cover the
requests behind each operation, their order, and the reasons for it. The behaviour a
configuration has to account for (waits, day-2 actions, shared objects, write-only values) is
summed up for users in the [guides of the registry documentation](https://registry.terraform.io/providers/davidfischer-ch/aria/latest/docs).


## Chapters

* [Relations and locks](relations-and-locks.md): an object held inside another one, written in one
  pass under a named lock.
* [Convergence](convergence.md): deletions retried on conflict, waits until an object is
  usable.
* [Read after write](read-after-write.md): where the state comes from when a reply is empty or
  wrong.
* [Write-only values](write-only.md): secrets that never reach the state, and the plan that still
  proposes to change them.
* [Icons and tags](icons-and-tags.md): one platform object shared by several resources, and the
  objects a destroy leaves in place.
* [API workarounds](api-workarounds.md): endpoint by endpoint, the behaviour and the technique.
* [The HTTP client](client.md): API versions, hosts, authentication and logs.
* [Listings](listings.md): three paging schemes, one walk.
* [Terraform modelling](modelling.md): generic resources, plan modifiers, models.
* [Tests](tests.md): fake API, acceptance fixtures and cleanup.


## What Terraform expects, and what the endpoints do

| Terraform expects | An endpoint | Technique | Chapter |
|-------------------|-------------|-----------|---------|
| One resource per object | Holds a sub-object only inside its parent | Read-modify-write of the parent, under a lock | [Relations and locks](relations-and-locks.md) |
| Writes in parallel | Fails on concurrent writes | A named lock per object or per kind | [Relations and locks](relations-and-locks.md) |
| One apply converges | Answers 409 while a dependency exists | Retry the delete, then poll until 404 | [Convergence](convergence.md) |
| A usable object when an operation returns | Imports or builds asynchronously | Poll until done, on by default | [Convergence](convergence.md) |
| A state equal to the next read | Replies empty, partial, masked or rounded | Read the object back | [Read after write](read-after-write.md) |
| A plan that shows every change | Never returns a secret | Store a checksum, alter the plan by hand | [Write-only values](write-only.md) |
| One resource, one object | Deduplicates icons by content | `keep_on_destroy` | [Icons and tags](icons-and-tags.md) |
