# Foundry

Foundry is a Go/Kubernetes service chassis: a small, explicit reference implementation for running a production-style gRPC service with debugging, metrics, structured logs, health, and feature flags.

It intentionally keeps the middleware stack visible instead of hiding it behind a framework. The goal is to show the operating model a team can copy into a real service.

## What It Includes

- gRPC API: `foundry.v1.FoundryService`
- Example RPCs: `SayHello`, `GetExperiment`, `GetRuntimeInfo`
- gRPC health, reflection, and channelz
- JSON `slog` access logs with request IDs, status codes, latency, service metadata, and flag decisions
- Prometheus metrics for Go/process runtime and gRPC golden signals
- HTTP admin/debug port with `/admin`, `/metrics`, `/debug/pprof/`, `/debug/vars`, `/debug/rpcz`, and `/debug/tracez`
- OpenFeature local feature flag provider with `foundry.new_greeting`
- Kubernetes manifests with probes, resources, security context, ServiceMonitor, and stable/canary examples
- A feature matrix comparing Foundry with Kratos, Go kit, go-zero, Encore.go, Service Weaver, Spring Boot Actuator, App Engine, Cloud Run, Dapr, Envoy, Istio, and Linkerd

## Run Locally

From this directory:

```bash
go run ./cmd/foundryd
```

The service listens on:

- gRPC: `localhost:50051`
- Admin/debug HTTP: `localhost:8080`

Example calls:

```bash
grpcurl -plaintext -d '{"name":"Ada"}' localhost:50051 foundry.v1.FoundryService/SayHello
grpcurl -plaintext -d '{}' localhost:50051 foundry.v1.FoundryService/GetExperiment
grpcurl -plaintext -d '{}' localhost:50051 foundry.v1.FoundryService/GetRuntimeInfo
grpcurl -plaintext localhost:50051 grpc.health.v1.Health/Check
```

Enable the sample experiment:

```bash
FEATURE_FOUNDRY_NEW_GREETING=true go run ./cmd/foundryd
```

## Debug Surface

The admin port is designed for internal access and port-forwarding, not public ingress.

```bash
curl localhost:8080/admin
curl localhost:8080/admin/info
curl localhost:8080/admin/ready
curl localhost:8080/metrics
go tool pprof http://localhost:8080/debug/pprof/profile
```

Legacy OpenCensus zPages are available at:

- `http://localhost:8080/debug/rpcz`
- `http://localhost:8080/debug/tracez`

They are included as a compatibility/debug reference because the request explicitly asked for a zPage-like interface. New instrumentation should prefer Prometheus/OpenTelemetry-compatible metrics and gRPC channelz/reflection.

## Configuration

| Environment variable | Default | Purpose |
| --- | --- | --- |
| `FOUNDRY_SERVICE_NAME` | `foundry` | Service name in logs, metrics, and runtime info |
| `FOUNDRY_VERSION` | `dev` | Version label |
| `FOUNDRY_COMMIT` | `unknown` | Build commit label |
| `FOUNDRY_ENVIRONMENT` | `local` | Environment label |
| `FOUNDRY_REVISION` | `local` | Revision/canary label |
| `FOUNDRY_GRPC_ADDR` | `:50051` | gRPC listen address |
| `FOUNDRY_HTTP_ADDR` | `:8080` | Admin/debug HTTP listen address |
| `FOUNDRY_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |
| `FEATURE_FOUNDRY_NEW_GREETING` | `false` | OpenFeature-backed sample experiment |
| `FOUNDRY_SHUTDOWN_GRACE_PERIOD` | `20s` | Graceful shutdown timeout |

## Kubernetes

Apply the reference manifests:

```bash
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml
```

If Prometheus Operator is installed:

```bash
kubectl apply -f k8s/servicemonitor.yaml
```

Canary example:

```bash
kubectl apply -f k8s/canary.yaml
```

Port-forward the internal admin port:

```bash
kubectl port-forward deploy/foundry 8080:8080
```

## Development

Regenerate protobuf bindings after editing `proto/foundry/v1/foundry.proto`:

```bash
PATH="$(go env GOPATH)/bin:$PATH" buf generate
```

Run tests:

```bash
go test ./...
```

Bazel target:

```bash
bazel build //foundry:foundryd
```

## Related Docs

- [Feature matrix](docs/feature-matrix.md)
- [Research notes](docs/research-notes.md)
