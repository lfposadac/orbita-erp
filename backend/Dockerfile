# syntax=docker/dockerfile:1
# ---- build ----
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/orbita ./cmd/api && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

# ---- runtime: sin shell, sin paquetes, usuario no root ----
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/orbita /orbita
COPY --from=build /out/seed /seed
USER nonroot:nonroot
EXPOSE 8080
# CMD (no ENTRYPOINT) para poder correr otros binarios: docker compose run --rm api /seed
CMD ["/orbita"]
