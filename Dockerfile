FROM golang:1.20-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o gateway ./cmd/gateway

FROM alpine:3.18
WORKDIR /app
COPY --from=build /app/gateway /app/gateway
EXPOSE 8080
ENTRYPOINT ["/app/gateway"]
