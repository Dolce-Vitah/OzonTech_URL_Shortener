FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /url-shortener ./cmd/url-shortener

FROM alpine:3.22

RUN adduser -D -H appuser
USER appuser

COPY --from=builder /url-shortener /url-shortener

EXPOSE 8080
ENTRYPOINT ["/url-shortener"]
