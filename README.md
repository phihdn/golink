# golink

URL shortener service, exercise project for EBVN06. Built with Go, Echo v5, Redis and a clean architecture layout.

## Project layout

| Path | Purpose |
| --- | --- |
| `cmd/api` | Entry point. Loads config, connects Redis, starts the server. |
| `pkg/redis` | Redis client built from env (viper), plus `InitMockRedis` for tests. |
| `pkg/logger` | zerolog logger built from `LOG_LEVEL` and `LOG_FORMAT`. |
| `pkg/random` | Random string generator (crypto/rand), shared by gen-pass passwords and short link codes. |
| `internal/config` | Environment based config (viper). |
| `internal/api` | Echo setup and route registration. |
| `internal/handler` | HTTP handlers. |
| `internal/service` | Business logic. |
| `internal/repository` | Redis access. |
| `internal/model` | Request and response types. |
| `internal/test/integration_test` | End to end tests against an in-memory Redis (miniredis). |
| `docs` | Generated Swagger spec. |

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | HTTP port. |
| `SERVICE_NAME` | `golink` | Name returned by the health check. |
| `INSTANCE_ID` | random UUID | Instance id returned by the health check. |
| `REDIS_ADDR` | `localhost:6379` | Redis address. |
| `REDIS_PASSWORD` | empty | Redis password. |
| `REDIS_DB` | `0` | Redis database number. |
| `APP_HOSTNAME` | empty | Public host clients use, e.g. `ebvn.top`. Swagger sends its requests there. Empty means the host that served the docs page. |
| `APP_BASE_PATH` | `/` | Public path prefix a reverse proxy adds, e.g. `/golink`. Swagger prepends it to every route. |
| `LOG_LEVEL` | `info` | Lowest level that is logged: `debug`, `info`, `warn`, `error`. |
| `LOG_FORMAT` | `json` | `json` writes one JSON object per line. `console` writes readable text for local runs. |

The Redis variables are read by `pkg/redis`. `redis.NewClient("CACHE")` reads `CACHE_REDIS_ADDR` and so on first, and falls back to the plain names.

`APP_HOSTNAME` and `APP_BASE_PATH` only change what Swagger shows. The app still serves its routes at the root (`/v1/...`, `/swagger/...`), so a proxy that publishes the app under a prefix must strip it. With nginx, `location /golink/ { proxy_pass http://app:8080/; }` forwards `/golink/v1/gen-pass` to `/v1/gen-pass`. Opening `/golink/swagger/index.html` on the app itself, without the proxy, answers 404.

## Getting started

```bash
make tools      # install mockery and swag
make hooks      # format Go code before every commit
make redis-up   # start Redis in Docker
make run        # start the API on :8080
```

Run the API and Redis together in Docker with `make docker-up`, and stop them with `make docker-down`. To run only the API image, use `make docker-run`: it builds the image and starts it against the Redis from `make redis-up` (`DOCKER_PORT=8081 make docker-run` picks another host port).

To publish the image for the VM, log in once with `docker login`, then run `make docker-push IMAGE=<dockerhub-user>/golink:v0.0.1`. It builds for `linux/amd64`, the usual VM architecture, even from an Apple Silicon Mac. Use `PLATFORM=linux/arm64` for an ARM VM.

The `Dockerfile` is multi-stage: a `golang` stage builds a static binary, and the final `alpine` image only contains that binary.

## Make targets

| Target | Description |
| --- | --- |
| `tools` | Install mockery and swag. |
| `hooks` | Point git at `.githooks`. The pre-commit hook runs `make fmt` and stops the commit when it reformats a staged file. |
| `fmt` | Format Go code with gofumpt, golines and goimports-reviser, the same tools and order the editor uses. Generated code in `docs/` and `mocks/` is skipped. |
| `mock` | Regenerate mocks from `.mockery.yml`. |
| `swag` | Regenerate the Swagger spec in `docs/`. |
| `test` | Run all tests with coverage. Writes `coverage.out` and `coverage.html` and fails below `COVERAGE_THRESHOLD` (default 80). |
| `test-unit` | Run unit tests only. |
| `test-integration` | Run integration tests only. |
| `run` | Start the API locally. |
| `redis-up` / `redis-down` | Start or stop Redis in Docker. |
| `docker-build` | Build the API image as `IMAGE` (default `golink:local`). |
| `docker-push` | Build `IMAGE` for `PLATFORM` (default `linux/amd64`) and push it to Docker Hub. `IMAGE` must be `<dockerhub-user>/<repo>[:tag]`. Run `docker login` first. |
| `docker-run` | Build the image, start Redis, then run the API container on `DOCKER_PORT` (default 8080). |
| `docker-up` / `docker-down` | Start or stop the API and Redis in Docker. |

## Logging

`pkg/logger` builds the zerolog logger from `LOG_LEVEL` and `LOG_FORMAT`, and every line carries `service_name` and `instance_id`. Logs go to stderr.

Every handler that answers 5xx first logs the real error. The message names the failed step, and the line adds the input that matters (`url` for shorten, `code` for redirect). The client only gets `{"error": "Internal Server Error"}`.

```json
{"level":"error","service_name":"golink","instance_id":"local-1","error":"dial tcp 127.0.0.1:6399: connect: connection refused","time":"2026-11-25T17:54:25-04:00","message":"health check failed"}
```

Run with `LOG_FORMAT=console` locally for readable, colored lines.

## API

Swagger UI is served at `http://localhost:8080/swagger/index.html`.

### GET /health-check

Pings Redis with the request context. Returns `200` with the service name and instance id, or `500 {"error": "Internal Server Error"}` when Redis does not answer.

```json
{"message": "OK", "service_name": "golink", "instance_id": "1f0c..."}
```

### GET /v1/gen-pass

Returns a random 10-character alphanumeric password as plain text.

### POST /v1/links/shorten

Generates a random 7-character code, stores `code -> url` in Redis and returns the code. `exp` is the lifetime in seconds. `0` or omitted means the link never expires.

The code is stored with `SET NX`, so checking that the code is free and saving it happen in one atomic step. When the code is already taken the service generates a new one, up to 5 attempts.

```bash
curl -X POST localhost:8080/v1/links/shorten \
  -H 'Content-Type: application/json' \
  -d '{"exp": 604800, "url": "https://example.com/a/long/path"}'
```

```json
{"code": "aB3dE6g", "message": "Shorten URL generated successfully!"}
```

Returns `400` for a malformed body, a missing or invalid URL (`validate:"required,url"`), or an `exp` outside 0 to 604800 seconds, which is 7 days (`validate:"gte=0,lte=604800"`). A malformed body answers `{"error": "Invalid Input"}`. A failed validation also lists every invalid field, named by its json key, with the rule that failed:

```json
{"error": "Invalid Input", "details": ["url is invalid (url)", "exp is invalid (lte)"]}
```

Returns `500 {"error": "Internal Server Error"}` when storing fails.

### GET /v1/links/redirect/{code}

Looks up the code in Redis and answers `302 Found` with the original url in the `Location` header, so a browser goes straight to it. It is 302, not 301, because links expire: browsers cache a 301 and would keep redirecting after the link is gone, while a 302 sends every visit through the server.

```bash
curl -i localhost:8080/v1/links/redirect/aB3dE6g
```

Returns `404 {"error": "Not Found"}` when the code does not exist or has expired, and `500 {"error": "Internal Server Error"}` when Redis fails.
