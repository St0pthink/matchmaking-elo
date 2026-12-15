#!/bin/bash

cd "$(dirname "$0")/.." || exit

for name in rating match matchmaking; do
  # Генерация gRPC кода
  protoc -I ./api \
    -I ./api/google/api \
    --go_out=./$name-service/internal/pb --go_opt=paths=source_relative \
    --go-grpc_out=./$name-service/internal/pb --go-grpc_opt=paths=source_relative \
    ./api/${name}_api/$name.proto

  # Генерация gRPC-Gateway
  protoc -I ./api \
    -I ./api/google/api \
    --grpc-gateway_out=./$name-service/internal/pb \
    --grpc-gateway_opt paths=source_relative \
    --grpc-gateway_opt logtostderr=true \
    ./api/${name}_api/$name.proto

  # Генерация OpenAPI
  protoc -I ./api \
    -I ./api/google/api \
    --openapiv2_out=./$name-service/internal/pb/swagger \
    --openapiv2_opt logtostderr=true \
    ./api/${name}_api/$name.proto
done

# Клиенты: matchmaking вызывает rating и match
for name in rating match; do
  protoc -I ./api \
    -I ./api/google/api \
    --go_out=./matchmaking-service/internal/pb --go_opt=paths=source_relative \
    --go-grpc_out=./matchmaking-service/internal/pb --go-grpc_opt=paths=source_relative \
    ./api/${name}_api/$name.proto
done
