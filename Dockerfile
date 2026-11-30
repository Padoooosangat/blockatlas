FROM golang:1.27.4-alpine AS builder

ARG SERVICE

RUN apk add --update --no-cache git build-base musl-dev linux-headers
RUN mkdir /build
WORKDIR /build
COPY go.mod .
COPY go.sum .
RUN go mod download
COPY . .
RUN go build -o bin/blockatlas ./cmd/$SERVICE

FROM alpine:3.22
RUN apk add --no-cache ca-certificates \
    && addgroup -S blockatlas \
    && adduser -S -G blockatlas -H -s /sbin/nologin blockatlas
COPY --from=builder /build/bin /bin/
COPY --from=builder /build/config.yml /config/

USER blockatlas
ENTRYPOINT ["/bin/blockatlas", "-c", "/config/config.yml"]
