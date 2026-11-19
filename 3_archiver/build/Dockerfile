FROM golang:1.26-alpine AS build

# needed for cgo
RUN apk add --no-cache build-base

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . ./

RUN CGO_ENABLED=1 go build -o /out/archiver ./cmd


FROM alpine:3.23

RUN apk add --no-cache ca-certificates

RUN adduser -D -u 10001 archiver \
    && mkdir /data \
    && chown archiver:archiver /data

COPY --from=build /out/archiver /usr/local/bin/archiver

USER archiver
WORKDIR /data

ENV ARCHIVER_PORT=8081 \
    ARCHIVER_DB_PATH=/data/archiver.db \
    NATS_URL=nats://nats:4222

VOLUME /data
EXPOSE 8081

ENTRYPOINT ["archiver"]
