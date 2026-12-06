FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY . .
RUN apk add --no-cache build-base linux-headers ca-certificates \
  && update-ca-certificates \
  && go build -trimpath -tags netgo -ldflags '-s -w -extldflags "-static"' -o /rpi-server .

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /rpi-server /rpi-server
CMD ["/rpi-server"]
