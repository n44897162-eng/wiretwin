# syntax=docker/dockerfile:1.7
# Multi-stage build for WireTwin: embedded Web Studio + static Go binary in scratch.
# Build: docker buildx build --platform linux/amd64,linux/arm64 -t wiretwin:local .
# Image size target: < 25 MB (scratch + stripped static binary + CA bundle).

FROM --platform=$BUILDPLATFORM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web ./
RUN mkdir -p /src/internal/server/dist && npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=1.0.0
ARG COMMIT=none
ARG BUILD_DATE=unknown
RUN apk add --no-cache ca-certificates
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/internal/server/dist ./internal/server/dist
RUN mkdir -p /out/tmp /out/data && \
    chown -R 65532:65532 /out/tmp /out/data && \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath \
      -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.buildDate=${BUILD_DATE}" \
      -o /out/wiretwin ./cmd/wiretwin

FROM scratch
LABEL org.opencontainers.image.source="https://github.com/n44897162-eng/wiretwin" \
      org.opencontainers.image.description="WireTwin — stateful traffic causal twin & streaming semantic diff engine" \
      org.opencontainers.image.licenses="MIT"
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/tmp /tmp
COPY --from=build /out/data /data
COPY --from=build /out/wiretwin /wiretwin
ENV TMPDIR=/tmp HOME=/data
USER 65532:65532
WORKDIR /data
EXPOSE 8080 8081 8090
ENTRYPOINT ["/wiretwin"]
CMD ["--help"]
