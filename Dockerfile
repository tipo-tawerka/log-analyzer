FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod download



RUN go build -o /app/analizer ./cmd/app/main.go

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/analizer /app/analizer

ENTRYPOINT ["/app/analizer"]