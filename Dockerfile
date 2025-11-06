FROM golang:1.21-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /wallet-service ./cmd/server


FROM alpine:latest
RUN apk add --no-cache ca-certificates
COPY --from=build /wallet-service /wallet-service
COPY configs/config.env /config.env
ENV GIN_MODE=release
CMD ["/wallet-service"]