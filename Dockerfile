# syntax=docker/dockerfile:1

FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build

WORKDIR /build
ENV CGO_ENABLED=0 GOTOOLCHAIN=local

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download && go mod verify

COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -mod=readonly -trimpath -buildvcs=false \
    -ldflags="-s -w" -o /out/tfstylus ./cmd/tfstylus

FROM scratch

ENV PATH=/usr/local/bin HOME=/home/nonroot
COPY --from=build --chmod=0555 /out/tfstylus /usr/local/bin/tfstylus
COPY --chmod=0444 LICENSE /licenses/LICENSE
USER 65532:65532
WORKDIR /src

ENTRYPOINT ["/usr/local/bin/tfstylus"]
CMD ["plan"]
