FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /cars .
FROM alpine:3.20
COPY --from=builder /cars /usr/local/bin/cars
ENV BIND_HOST=0.0.0.0
EXPOSE 8080 9090
USER 10001
HEALTHCHECK --interval=5s --timeout=2s --retries=3 CMD wget -qO- http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["/usr/local/bin/cars"]
