FROM golang:1.22-alpine AS builder
WORKDIR /src

COPY go.mod .
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -o /go-gateway .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates curl
COPY --from=builder /go-gateway /go-gateway
EXPOSE 8080
ENTRYPOINT ["/go-gateway"]
