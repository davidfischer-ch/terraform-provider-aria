# The HTTP client

Every request of the provider goes through one client. This chapter covers where a request goes,
the API version it carries, how the provider authenticates, its configuration, and what the logs
hold.

`AriaClient` holds one HTTP client (resty) per host, the access token, the log levels and the named
locks. The provider builds it once, in `Configure`, and every resource and data source shares it.


## Where a request goes

![Where a request goes](where-a-request-goes.archimate.svg)

* **Two hosts at most.** Every request goes to `host`, except the paths under `vco/`, Orchestrator's
  own API. With a standalone Orchestrator, those go to the Orchestrator host. The paths under `vro/`
  belong to Aria Automation's gateway to Orchestrator and stay on `host`.
* **One token for both.** A standalone Orchestrator shares Aria Automation's identity provider, and
  the access token of `host` authenticates on it.
* **The Orchestrator host by name.** `vro_integration_name` names the Orchestrator integration
  instead of its URL. At configuration, the provider walks the integrations of the organization,
  keeps those of the Orchestrator type with that name, requires exactly one, and takes its endpoint
  URL. `vro_host` and `vro_integration_name` are mutually exclusive; either one must be an absolute
  `http` or `https` URL once resolved.


## The API version of a path

Most services of Aria Automation version their API by a query parameter, `apiVersion`. The client
adds it from the first segment of the path:

| Path prefix       | `apiVersion` |
|-------------------|--------------|
| `abx`             | `2019-09-12` |
| `blueprint`       | `2019-09-12` |
| `properties`      | `2019-09-12` |
| `catalog`         | `2020-08-25` |
| `policy`          | `2020-08-25` |
| `form-service`    | `1.0`        |
| `iaas`            | `2021-07-15` |
| `project-service` | `2019-01-15` |
| `platform`        | `2023-01-01` |
| `deployment`      | none         |
| `event-broker`    | none         |
| `icon`            | none         |
| `vco`, `vro`      | none         |

A path with an unknown prefix panics: it is a programming error, caught by the first test calling
it, never a runtime condition.


## Authentication

| Configured | Exchange |
|------------|----------|
| `access_token` | None: the token is used as is |
| `refresh_token` | `POST iaas/api/login`, JSON `{"refreshToken": ...}`: Aria Automation 8.x |
| `refresh_token` and `tenant` | `POST tm/oauth/tenant/<tenant>/token`, form `grant_type=refresh_token`: VCF 9 |

The VCF 9 endpoint carries no `apiVersion` and is called outside the path routing. The exchange
runs once per provider process; the access token is not renewed during an apply.


## Configuration

| Attribute                | Environment variable          |
|--------------------------|-------------------------------|
| `host`                   | `ARIA_HOST`                   |
| `vro_host`               | `ARIA_VRO_HOST`               |
| `vro_integration_name`   | `ARIA_VRO_INTEGRATION_NAME`   |
| `tenant`                 | `ARIA_TENANT`                 |
| `refresh_token`          | `ARIA_REFRESH_TOKEN`          |
| `access_token`           | `ARIA_ACCESS_TOKEN`           |
| `insecure`               | `ARIA_INSECURE`               |
| `ok_api_calls_log_level` | `ARIA_OK_API_CALLS_LOG_LEVEL` |
| `ko_api_calls_log_level` | `ARIA_KO_API_CALLS_LOG_LEVEL` |

* **An attribute unknown at configuration** (computed from a resource not applied yet) fails the
  configuration, instead of building a client from a partial value.
* **Every request** has a timeout of 300 s; `insecure` skips the TLS verification.


## Logs

Every request is logged with its URL, method, body, status, expected statuses, duration and reply.
A successful one at `ok_api_calls_log_level`, a failed one at `ko_api_calls_log_level`.

* **Redacted keys**, at any depth of a JSON body: `access_token`, `password`, `refresh_token`,
  `refreshToken`, `systemCredentials`, `token`, `value`.
* **Icon content**: the body of a `GET` on `icon/api/icons` is logged as `<THE ICON>`.

Why `value` among the keys: it is the field of a secret, a sensitive constant and a secure string.
