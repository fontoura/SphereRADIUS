# Configuration reference

This page describes how to configure Sphere RADIUS v0.1. There are two kinds of configuration:

- The Control Plane YAML file, which holds all shared settings.
- The radlet bootstrap environment variables, which tell a radlet how to reach
  the Control Plane.

Radlets do not have their own config file. They pull their runtime config from the Control Plane after they register.

## Control Plane YAML file

The Control Plane reads a single YAML file at startup. Pass its path with the `-config` flag (default `config.yaml`). If the file is missing or any required field is invalid, the Control Plane logs a clear error and exits.

Example:

```yaml
server:
  host: 0.0.0.0
  port: 8080

auth:
  auth1:
    type: ldap
    url: ldap://ldap:389
    bind_dn: cn=admin,dc=example,dc=org
    bind_password: admin
    base_dn: dc=example,dc=org
    user_filter: (uid={username})
    user_password_attribute: userPassword

radius:
  default_deployment:
    listen_ip: 0.0.0.0
    auth_port: 1812
    shared_secret: testing123
    auth_sources:
      - auth1

status:
  heartbeat_interval_seconds: 10
  stale_after_seconds: 30
```

### server

| Field  | Type   | Description                                  |
| ------ | ------ | -------------------------------------------- |
| `host` | string | Address the HTTP server binds to.            |
| `port` | int    | HTTP port, between 1 and 65535.              |

The HTTP server exposes the radlet API under `/api/v1` and the GraphQL monitoring API under `/graphql`. Both paths are fixed in v0.1.

### auth

Each key under `auth` defines a named authentication source. The key name (for example `auth1`) is how deployments reference it. Only the `ldap` type is supported in v0.1.

| Field                     | Type   | Description                                              |
| ------------------------- | ------ | -------------------------------------------------------- |
| `type`                    | string | Must be `ldap` in v0.1.                                  |
| `url`                     | string | LDAP server URL, `ldap://` or `ldaps://`.                |
| `bind_dn`                 | string | DN used to bind as a service account for the user search.|
| `bind_password`           | string | Password for the service bind.                           |
| `base_dn`                 | string | Base DN for the user search.                             |
| `user_filter`             | string | Search filter. Must contain the `{username}` placeholder.|
| `user_password_attribute` | string | Password attribute name. Reserved for future use.        |

The radlet authenticates a user by binding as the service account, searching for the user entry with `user_filter` (with `{username}` replaced by the input username), then binding again as the found entry using the supplied password.

### radius

Each key under `radius` defines a RADIUS deployment with its own listener.

| Field           | Type     | Description                                         |
| --------------- | -------- | --------------------------------------------------- |
| `listen_ip`     | string   | IP address the RADIUS listener binds to.            |
| `auth_port`     | int      | UDP auth port, between 1 and 65535.                 |
| `shared_secret` | string   | RADIUS shared secret for this deployment.           |
| `auth_sources`  | []string | Ordered list of auth source names to try.           |

Each name in `auth_sources` must match a key under `auth`. Sources are tried in order; the first success accepts the request.

### status

| Field                        | Type | Description                                             |
| ---------------------------- | ---- | ------------------------------------------------------- |
| `heartbeat_interval_seconds` | int  | How often radlets send status updates.                  |
| `stale_after_seconds`        | int  | A radlet is marked stale after this long with no update.|

`stale_after_seconds` must be greater than `heartbeat_interval_seconds`.

## Radlet bootstrap environment variables

A radlet reads only these environment variables at startup. Everything else comes from the Control Plane.

| Variable              | Required | Description                                             |
| --------------------- | -------- | ------------------------------------------------------- |
| `RADLET_ID`           | yes      | Unique ID for this radlet.                              |
| `CONTROL_PLANE_URL`   | yes      | Base URL of the Control Plane, for example `http://control-plane:8080`. |
| `CONTROL_PLANE_TOKEN` | no       | Bearer token sent on all `/api/v1` calls.               |

If `CONTROL_PLANE_TOKEN` is set, the radlet sends it as a `Bearer` token in the `Authorization` header. In v0.1 the Control Plane accepts but does not enforce this token; it is reserved for future service to service authentication.

## Secrets

In v0.1 secrets such as the LDAP bind password and the RADIUS shared secret are stored in plain text in the YAML file. This is acceptable for development and early testing only. Stronger secret handling is future work.
