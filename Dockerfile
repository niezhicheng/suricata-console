FROM golang:1.22-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod ./
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -ldflags "-s -w" -o /out/suricata-console ./cmd/suricata-console

FROM alpine:3.20
RUN apk add --no-cache ca-certificates iproute2 docker-cli
WORKDIR /app
COPY --from=build /out/suricata-console /usr/local/bin/suricata-console
ENV LISTEN=:8080 \
    DATA_DIR=/data \
    SURICATA_LIB_DIR=/opt/sites/suricata/data/lib \
    SURICATA_LOG_DIR=/opt/sites/suricata/data/log \
    SURICATA_IMAGE=jasonish/suricata:7.0 \
    SURICATA_CONTAINER=suricata
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["suricata-console"]
