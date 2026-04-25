# Foundry Feature Matrix

Legend: `Built-in` means the project ships the behavior directly. `Supported` means the ecosystem has a first-class path. `Example` means Foundry includes a copyable implementation. `External` means it typically depends on another product. `Not a goal` means the framework deliberately avoids that layer.

| Capability | Foundry | Kratos | Go kit | go-zero | Encore.go | Service Weaver | Spring Boot Actuator | App Engine | Cloud Run | Dapr | Envoy admin | Istio | Linkerd |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| gRPC-first service support | Built-in | Built-in | Supported | Built-in | Supported | Supported | Supported | External | External | External | External | External | External |
| Kubernetes manifests/probes | Example | Example | External | Example | External | External | External | Built-in platform | Built-in platform | Example | External | Built-in | Built-in |
| Health/readiness/liveness | Built-in | Built-in | External | Built-in | Built-in | Supported | Built-in | Built-in platform | Built-in platform | Built-in sidecar APIs | Built-in | Built-in | Built-in |
| Structured request logging | Built-in | Built-in | Supported | Built-in | Built-in | Supported | Built-in | Built-in platform | Built-in platform | Supported | Built-in access logs | Supported | Supported |
| Runtime/admin debug interface | Built-in | Supported | External | Supported | Built-in platform | Supported | Built-in | Built-in platform | Built-in platform | Built-in sidecar APIs | Built-in | Built-in dashboard/APIs | Built-in dashboard/APIs |
| pprof/runtime inspection | Built-in | Supported | External | Supported | Supported | Supported | JVM tools instead | External | External | External | Not a goal | External | External |
| zPages or RPC debug equivalent | Built-in zPages + channelz | External | External | External | External | Supported telemetry | Actuator equivalent | Cloud Trace/logs | Cloud Trace/logs | External | Admin stats/config | Telemetry APIs | Telemetry APIs |
| Prometheus metrics | Built-in | Built-in | Supported | Built-in | Supported | Supported | Supported | Cloud Monitoring | Cloud Monitoring | Built-in | Built-in stats | Built-in | Built-in |
| OpenTelemetry alignment | Example/docs | Supported | Supported | Supported | Built-in platform | Built-in | Supported | Cloud Trace | Cloud Trace | Built-in | Supported | Built-in | Supported |
| Feature flags/experiments | Built-in OpenFeature example | External | External | External | External | External | External | Traffic splitting | Revisions/traffic split | External | Runtime config only | Traffic policy | Traffic policy |
| Revision/canary rollout story | Example | External | External | Example | Built-in deploy platform | Built-in deploy model | External | Built-in versions | Built-in revisions | External | Weighted routing via xDS | Built-in | Built-in |
| Local developer experience | Example | Built-in tooling | Library-level | Built-in tooling | Built-in cloud/dev loop | Built-in dev loop | Built-in | Emulator/dev server | Local container | Built-in sidecars | Admin only | Requires cluster/tooling | Requires cluster/tooling |
| Framework lock-in level | Low | Medium | Low | Medium | High | Medium | High | High platform | High platform | Medium sidecar | Medium proxy | Medium mesh | Medium mesh |
| Intended use case | Copyable Go service chassis | Full Go microservice framework | Composable toolkit | Full Go microservice framework | Backend platform | Distributed Go app runtime | JVM app operations | Managed app platform | Managed container platform | Sidecar building blocks | Proxy diagnostics | Service mesh control | Lightweight service mesh |

## Takeaways

Foundry borrows product ideas from these systems without adopting their runtime:

- From Spring Boot Actuator: predictable admin and health endpoints.
- From App Engine and Cloud Run: revisions, rollout vocabulary, and clear runtime metadata.
- From Dapr: operational building blocks are explicit and replaceable.
- From Envoy, Istio, and Linkerd: golden metrics, admin/debug posture, and internal-only control surfaces.
- From Kratos, go-zero, Go kit, Encore.go, and Service Weaver: Go services need a strong local developer path, but this repo benefits from a transparent reference implementation rather than a framework migration.
