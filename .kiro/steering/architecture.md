# Architecture

## Backend

Entrypoint: `cmd/server.go`
Host: `0.0.0.0`
Port: `8080`

## Frontend

The frontend will consume the backend API.

No authentication is required for now.

## Docker environment

Two docker compose services are created:

- backend: serve the backend application
- frontend: serve the frontend application

A `docker-compose.override.yml` file is used to override the default configuration, using `air` to enable live reloading.
