# Tech stack

The backend is developed in Go, using Gin as the web framework.

- `air` will be used for live reloading during development.
- `slog` will be used for structured logging.
- `.env` files will be used for environment variable configuration.

The frontend is a simple Vue.js application using Tailwind CSS.

## Deployment

The application will be deployed using Docker. The host machine will clone this repository, do `docker compose up` and that's it.
