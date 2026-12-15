FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/service ./cmd/app

FROM alpine:3.22
WORKDIR /app
COPY --from=build /bin/service ./service
COPY config.docker.yaml ./config.yaml
COPY internal/pb/swagger/matchmaking_api/matchmaking.swagger.json ./swagger.json
ENV configPath=/app/config.yaml
ENV swaggerPath=/app/swagger.json
CMD ["./service"]
