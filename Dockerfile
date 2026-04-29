FROM golang:1.26.2-alpine3.23 AS builder
WORKDIR /app
COPY go.mod go.sum .
RUN go mod download
COPY . /app
RUN go build -o /subscription-service ./cmd/api

FROM alpine:3.23
WORKDIR /app
COPY --from=builder /subscription-service .
EXPOSE 8080
CMD ["./subscription-service"]