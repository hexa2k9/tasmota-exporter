FROM --platform=$BUILDPLATFORM cgr.dev/chainguard/wolfi-base:latest AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src

RUN apk add --no-cache go-1.27

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY cmd ./cmd
COPY pkg ./pkg
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/app ./cmd

FROM cgr.dev/chainguard/wolfi-base:latest

WORKDIR /work
COPY --from=builder /out/app app

USER 65534:65534
EXPOSE 9092

CMD ["/work/app"]
