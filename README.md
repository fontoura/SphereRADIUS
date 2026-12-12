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
/docs        Setup, configuration, and release notes.
```

## Documentation

- [Configuration reference](docs/configuration.md): Control Plane YAML config and radlet bootstrap environment variables.
- [Release notes](docs/release-notes-v0.1.md): what is in v0.1 and its known limitations.

## Building

All four binaries build with the Makefile:

```sh
make build
```

Binaries are written to `bin/`. Run the tests and linters with:

```sh
make test
make lint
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
