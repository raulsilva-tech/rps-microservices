FROM golang:1.25 as builder
WORKDIR /app
COPY . .
WORKDIR /app/services/stock-service
RUN CGO_ENABLED=0 GOOS=linux go build -o stock-service

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/services/stock-service/stock-service .