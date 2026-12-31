FROM golang:1.27.5-bookworm AS build
WORKDIR /src/server
COPY shared/go.mod shared/go.sum ../shared/
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY shared/ ../shared/
COPY server/ ./
ARG BUILD_VERSION=dev
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -ldflags="-X main.version=${BUILD_VERSION}" -o /out/learnify-server ./cmd/server

FROM ubuntu:24.04
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/learnify-server /app/learnify-server
WORKDIR /app
RUN mkdir -p data/attachments && chown -R 1000:1000 data
USER 1000:1000
ENTRYPOINT ["/app/learnify-server"]
