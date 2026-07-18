FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /out/loadtester ./cmd/loadtester

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/loadtester /usr/local/bin/loadtester
ENTRYPOINT ["/usr/local/bin/loadtester"]
