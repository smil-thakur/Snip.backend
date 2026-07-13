# ---- Build stage ----
# Compiles a static Linux binary; this stage is discarded after build, so its
# size doesn't affect the final image.
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Cached separately from the source copy below, so `go mod download` only
# re-runs when go.mod/go.sum actually change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 gives a fully static binary with no libc dependency, which is
# what lets the runtime stage below be a minimal, shell-less distroless image.
# -ldflags="-s -w" strips debug symbols to shrink the binary a bit.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server

# ---- Runtime stage ----
# distroless/static: no shell, no package manager, just enough libc-free
# runtime to run a static Go binary. A few MB total instead of hundreds —
# smaller image pulls faster on cold start and costs less to store.
FROM gcr.io/distroless/static-debian12

COPY --from=builder /server /server

# Cloud Run sets $PORT itself and expects the container to listen on it;
# main.go already reads PORT from the environment with a default, so no
# code change is needed. EXPOSE here is documentation, not enforcement.
EXPOSE 8080

ENTRYPOINT ["/server"]
