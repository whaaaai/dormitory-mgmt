# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS builder
WORKDIR /app

ENV GOPROXY=https://goproxy.cn,direct

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main .

FROM alpine:3.20
WORKDIR /app

RUN apk --no-cache add ca-certificates
COPY --from=builder /app/main /app/main
COPY templates ./templates
COPY static ./static

ENV PORT=8080
EXPOSE 8080

CMD ["/app/main"]
