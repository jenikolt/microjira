FROM --platform=$BUILDPLATFORM node:24.21.0-bookworm-slim AS web
ARG VERSION=dev
WORKDIR /src/web
COPY web/package.json web/package-lock.json web/.npmrc ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY web/ ./
RUN VITE_APP_VERSION=$VERSION npm run build

FROM --platform=$BUILDPLATFORM golang:1.27.2-trixie AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY . .
COPY --from=web /src/web/dist ./web/dist
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -tags embedspa,timetzdata -trimpath \
      -ldflags "-X main.version=${VERSION}" \
      -o /out/microjira ./cmd/microjira \
 && mkdir -p /out/data

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/microjira /microjira
COPY --from=build --chown=65532:65532 /out/data /data
ENV MICROJIRA_DATA_DIR=/data
EXPOSE 8080
VOLUME /data
HEALTHCHECK CMD ["/microjira","healthcheck"]
ENTRYPOINT ["/microjira"]
