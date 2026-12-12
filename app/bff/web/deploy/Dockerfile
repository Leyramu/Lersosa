# syntax=docker/dockerfile:1.29

FROM golang:1.27.4-alpine AS builder

ARG APP_RELATIVE_PATH

ENV GOPROXY=https://goproxy.cn,direct

WORKDIR /src

RUN apk add --no-cache make git ca-certificates tzdata

COPY . /src

WORKDIR /src/app/${APP_RELATIVE_PATH}

RUN make build


FROM alpine:3.25.0

ARG APP_RELATIVE_PATH

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /src/app/${APP_RELATIVE_PATH}/bin/server /app/server

EXPOSE 8001
EXPOSE 8443/udp
EXPOSE 9001

VOLUME /data/conf

CMD ["./server", "-conf", "/data/conf"]
