FROM golang:1.24.0 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o app ./cmd

FROM gcr.io/distroless/base-debian12
WORKDIR /app

COPY --from=builder /app/app .
COPY --from=builder /app/config ./config

EXPOSE 8080
ENTRYPOINT ["./app", "--mode=order-service"]