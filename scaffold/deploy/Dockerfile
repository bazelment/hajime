FROM golang:1.24-bookworm AS builder

RUN go install github.com/bazelbuild/bazelisk@latest
ENV PATH="/root/go/bin:${PATH}"

WORKDIR /src
COPY . .
RUN bazel build //scaffold/cmd/greeter:greeter

FROM gcr.io/distroless/base-debian12:nonroot

COPY --from=builder /src/bazel-bin/scaffold/cmd/greeter/greeter_/greeter /greeter

EXPOSE 50051 8081

ENTRYPOINT ["/greeter"]
