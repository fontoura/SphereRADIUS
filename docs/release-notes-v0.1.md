# Sphere RADIUS v0.1 release notes

Version 0.1 delivers a working end to end RADIUS platform for development and early testing. It is not hardened for production use.

## What is included

- Control Plane that loads and validates a YAML config at startup.
- Data Plane (radlet) that registers with the Control Plane, pulls its config, serves RADIUS, and reports status.
- LDAP authentication as the first auth backend, with named auth sources.
- Basic RADIUS Access-Request handling: Access-Accept on success, Access-Reject on failure.
- GraphQL monitoring API at `/graphql` with `radlets`, `radlet(id)`, and `systemStatus` queries.
- `spherad` CLI with a `status` command that prints a system summary and a radlet table.
- `spherad-testclient` for sending test Access-Request packets.
- Docker Compose environment with the Control Plane, one radlet, and an LDAP server seeded with sample users.

## Executables

| Binary                 | Description                     | Built from              |
| ---------------------- | ------------------------------- | ----------------------- |
| `spherad-controlplane` | Control Plane service.          | `cmd/spherad-controlplane` |
| `spherad-dataplane`    | Data Plane service (radlet).    | `cmd/spherad-dataplane` |
| `spherad`              | CLI client for status viewing.  | `cmd/spherad-cli`       |
| `spherad-testclient`   | RADIUS test client.             | `cmd/spherad-testclient`|

## Acceptance criteria

All v0.1 acceptance criteria are met:

1. Control Plane starts from YAML and validates required fields.
2. Radlet registers and appears in status queries.
3. Radlet pulls config and starts RADIUS listener(s).
4. LDAP valid user request returns Access-Accept.
5. LDAP invalid user or password returns Access-Reject.
6. Radlet sends heartbeat and counters to the Control Plane.
7. GraphQL queries return live radlet status.
8. `spherad status` shows system and radlet status.
9. `spherad-testclient` can send a request and display the response.
10. `docker compose up` brings up a working demo environment.

## Known limitations

- Single Control Plane instance only. No high availability.
- Config is read once at startup. There are no config write APIs; changing config requires a restart.
- Only the `ldap` auth source type is supported.
- Only RADIUS Access-Request is handled. No accounting, CoA, or advanced attributes.
- No TLS and no enforced service to service authentication. The optional `CONTROL_PLANE_TOKEN` is accepted but not enforced.
- Secrets are stored in plain text in the YAML config.
- Not tuned or hardened for production scale.

## Platform notes

The stack has been verified on Docker Desktop for Windows and on native Linux (WSL2). On Docker Desktop for Windows, host-to-container UDP can be unreliable, so the smoke test runs the RADIUS test client inside the Compose network rather than over the published host port.

## Future work

- Add a database backend for authentication.
- Add config update APIs in the Control Plane.
- Add TLS and stronger service to service authentication.
- Add accounting and more RADIUS attributes.
- Add Control Plane high availability.
