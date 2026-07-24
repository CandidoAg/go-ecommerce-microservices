FROM golang:alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
RUN go install github.com/swaggo/swag/cmd/swag@latest
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN /go/bin/swag init -g cmd/main.go --output ./docs || /go/bin/swag init -g main.go --output ./docs || true
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

FROM alpine:latest
WORKDIR /app
RUN mkdir -p /app/data
COPY --from=builder /app/main .
COPY --from=builder /app/docs ./docs
EXPOSE 8084
CMD ["./main"]