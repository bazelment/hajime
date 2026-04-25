FROM golang:1.24 AS build

WORKDIR /src
COPY foundry/go.mod foundry/go.sum ./
RUN go mod download
COPY foundry/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/foundryd ./cmd/foundryd

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/foundryd /foundryd
USER nonroot:nonroot
EXPOSE 50051 8080
ENTRYPOINT ["/foundryd"]
