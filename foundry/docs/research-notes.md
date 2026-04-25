# Foundry Research Notes

Foundry is intentionally a service chassis rather than a framework. The reference implementation keeps the core choices visible so teams can copy, replace, or remove pieces without learning a new runtime.

## Product Patterns

- Spring Boot Actuator packages health, info, metrics, and runtime diagnostics into a predictable management surface. Foundry mirrors that with `/admin`, `/admin/info`, `/admin/live`, `/admin/ready`, `/metrics`, pprof, expvar, and zPages.
- Google App Engine and Cloud Run make revisions, versions, and traffic splitting part of the product vocabulary. Foundry mirrors this with `FOUNDRY_REVISION`, Kubernetes revision labels, stable/canary Services, and feature flag examples.
- Dapr provides sidecar building blocks for state, pub/sub, secrets, config, and workflows. Foundry does not add a sidecar, but uses the same idea of replaceable operational blocks by keeping feature flags, metrics, logging, and admin surfaces isolated.
- Envoy, Istio, and Linkerd treat diagnostics as operational surfaces. Foundry follows the same posture: debug endpoints are powerful, internal-only by default, and documented for port-forward access.

## Go Frameworks

- Kratos and go-zero are full microservice frameworks with strong conventions. They are good candidates when a team wants a framework to own transport, config, logging, metrics, and code generation.
- Go kit is a composable toolkit. It is useful for explicit architecture but leaves more integration work to the service owner.
- Encore.go and Service Weaver optimize the local-to-cloud developer workflow and deployment model. They are compelling when the runtime/platform is part of the choice.
- Foundry avoids adopting these directly because Hajime is a starter/reference repo. A visible stack based on gRPC-Go, go-grpc-middleware, Prometheus, OpenFeature, and Kubernetes manifests is easier to inspect and transplant.

## Sources

- Spring Boot Actuator: https://docs.spring.io/spring-boot/docs/current/reference/html/actuator.html
- App Engine traffic splitting: https://cloud.google.com/appengine/docs/standard/splitting-traffic
- Cloud Run health checks: https://cloud.google.com/run/docs/configuring/healthchecks
- Dapr building blocks: https://docs.dapr.io/concepts/building-blocks-concept/
- Envoy admin interface: https://www.envoyproxy.io/docs/envoy/latest/operations/admin
- Istio traffic management: https://istio.io/latest/docs/concepts/traffic-management/
- Linkerd telemetry: https://linkerd.io/2/features/telemetry/
- gRPC health checking: https://grpc.io/docs/guides/health-checking/
- gRPC OpenTelemetry metrics: https://grpc.io/docs/guides/opentelemetry-metrics/
- OpenFeature Go SDK: https://openfeature.dev/docs/reference/sdks/server/go/
