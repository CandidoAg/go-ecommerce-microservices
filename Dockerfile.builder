FROM golang:alpine AS builder
RUN apk add --no-cache git
RUN go install github.com/swaggo/swag/cmd/swag@latest