# Sphere RADIUS (SpheRad)

Sphere RADIUS is a RADIUS platform split into two main services:

- Control Plane: management and configuration.
- Data Plane: packet processing.

## Status

This project is at version 0.1 and is intended for development and early testing only.

## Executables

- `spherad-controlplane`: Control Plane service.
- `spherad-dataplane`: Data Plane service (radlet).
- `spherad`: CLI client for viewing system status.
- `spherad-testclient`: RADIUS test client.

## Repository layout

```text
/cmd         Executable entry points.
/internal    Internal packages.
/deploy      Docker Compose and seed data.
```

## Local development environment

A Docker Compose stack brings up the Control Plane, one radlet, and an LDAP server seeded with sample users.

```sh
cd deploy
docker compose up --build
```

The stack exposes:

- Control Plane API on port 8080 (for the `spherad` CLI).
- Radlet RADIUS auth port on UDP 1812 (for `spherad-testclient`).

Sample LDAP users are `alice` (password `alicepass`) and `bob` (password `bobpass`). Example test request against the running radlet:

```sh
spherad-testclient --server localhost --secret testing123 --username alice --password alicepass
```
