FROM golang:1.25.1 AS builder
WORKDIR /src

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /build/app ./cmd/app

FROM alpine:3.19
RUN addgroup -S app && adduser -S app -G app

COPY --from=builder /build/app /usr/local/bin/app
COPY cmd/app/config/config.json /app/cmd/app/config/config.json

ENV CONFIG_PATH=/app/cmd/app/config/config.json

WORKDIR /app
EXPOSE 8080
USER app
ENTRYPOINT ["/usr/local/bin/app"]
