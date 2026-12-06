FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY . .
RUN apk add --no-cache ca-certificates \
  && update-ca-certificates \
  && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /rpi-server .

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /rpi-server /rpi-server
CMD ["/rpi-server"]
