# syntax=docker/dockerfile:1

# --- Build stage -------------------------------------------------------
FROM golang:1.23-alpine AS build

WORKDIR /src

# Cache module downloads separately from source so `go mod download` only
# reruns when go.mod/go.sum actually change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 produces a statically linked binary that runs on the
# scratch/distroless base below, which ships no libc.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# --- Runtime stage -------------------------------------------------------
# distroless/static has no shell, no package manager, and no other OS
# binaries, minimizing the container's attack surface. The nonroot variant
# already runs as an unprivileged user (uid 65532).
FROM gcr.io/distroless/static-debian12:nonroot AS runtime

WORKDIR /

COPY --from=build /out/api /api

USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/api"]
