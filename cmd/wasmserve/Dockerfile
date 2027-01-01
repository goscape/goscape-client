# The browser client: a page that plays the game, and the small server it comes
# from, which passes everything else on to a goscape server (-backend).
#
# `make web-image` builds it.

ARG GO_VERSION=1.27

# Building happens on the machine's own architecture, whatever the image is
# for: Go builds for another one, and the page is the same for all.
#
# https://hub.docker.com/_/golang
FROM --platform=$BUILDPLATFORM docker.io/golang:${GO_VERSION} AS build
# Only for those who cannot reach Go's own module proxy.
ARG GOPROXY
WORKDIR /go/src
# First, so that changing the code does not download the modules again.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG IMAGE_TAG=unknown
ARG GIT_REVISION=unknown
ARG GIT_BRANCH=unknown
RUN make wasm BUILD_TAG="${IMAGE_TAG}" GIT_REVISION="${GIT_REVISION}" GIT_BRANCH="${GIT_BRANCH}"
# The licences of what the page is made of. The server beside it is made of Go's
# own library alone, whose licence is always among them.
RUN go run ./tools/notices -o THIRD_PARTY_NOTICES -targets js/wasm ./cmd/client
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
      go build -trimpath -ldflags "-s -w" -o /wasmserve ./cmd/wasmserve

# https://github.com/googlecontainertools/distroless
FROM gcr.io/distroless/static-debian13:nonroot

ARG IMAGE_TAG=unknown
LABEL org.opencontainers.image.title="goscape-client-web" \
      org.opencontainers.image.description="RuneScape client in Go, for the browser" \
      org.opencontainers.image.source="https://github.com/goscape/goscape-client" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${IMAGE_TAG}"

COPY --from=build /wasmserve /usr/bin/wasmserve
COPY --from=build /go/src/build/web /usr/share/goscape-client
COPY --from=build /go/src/LICENSE /go/src/NOTICE /go/src/THIRD_PARTY_NOTICES /usr/share/doc/goscape-client/

# In numbers, for runAsNonRoot in Kubernetes.
USER 65532:65532

EXPOSE 8080

ENTRYPOINT ["/usr/bin/wasmserve", "-dir=/usr/share/goscape-client", "-addr=:8080"]
# The goscape server of the same revision, where its web pages are.
CMD ["-backend=http://goscape:8080"]
