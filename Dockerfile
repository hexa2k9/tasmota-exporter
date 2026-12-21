FROM golang:1.27-alpine3.24 AS builder

WORKDIR /tasmota-exporter/
COPY . .

RUN set -eux \
    && export ARCH=$(uname -m) \
    && if [[ "${ARCH}" == "aarch64" ]]; then export PLAT="arm64"; elif [[ "${ARCH}" == "x86_64" ]]; then export PLAT="amd64"; else exit 1; fi \
    && go mod download \
    && CGO_ENABLED=0 GOOS=linux GOARCH=${PLAT} go build -trimpath -ldflags="-s -w" -o app ./cmd

FROM alpine:3.25

RUN set -eux \
    && apk --no-cache upgrade

WORKDIR /work
COPY --from=builder /tasmota-exporter/app app

USER 65534:65534
EXPOSE 9092

CMD ["/work/app"]
