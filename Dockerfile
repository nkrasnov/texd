# ---- build stage ----
FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/nkrasnov/texd/internal/app.Version=${VERSION}" \
    -o /texd ./cmd/texd

# Prepare a writable data directory owned by the nonroot user (uid 65532).
RUN mkdir -p /data && touch /data/.keep && chown -R 65532:65532 /data

# ---- run stage: distroless static (CA certs + tzdata, no shell) ----
FROM gcr.io/distroless/static-debian12
COPY --from=build /texd /usr/local/bin/texd
COPY --from=build --chown=65532:65532 /data /data
USER 65532:65532
WORKDIR /data
VOLUME ["/data"]
EXPOSE 80 443 8080
ENTRYPOINT ["/usr/local/bin/texd"]
