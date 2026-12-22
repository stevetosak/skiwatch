# syntax=docker/dockerfile:1

# The migrations are embedded in the binary, so the runtime image needs the
# binary only.
FROM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
# .dockerignore names the files of the build context.
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/skiwatch ./cmd/skiwatch

# distroless static holds the CA certificates and the time zones, and no shell.
# So there is no HEALTHCHECK: nothing in the image could call /health/live, and
# Kubernetes has its own probes.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/skiwatch /skiwatch
# Numeric, so that Kubernetes' runAsNonRoot can verify it.
USER 10001:10001
EXPOSE 8080 9090
ENTRYPOINT ["/skiwatch"]
CMD ["serve"]
