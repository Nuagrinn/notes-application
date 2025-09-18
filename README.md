# Product API (капстоун недели 1)

## Запуск
export DATABASE_URL=postgres://user:pass@localhost:5432/app?sslmode=disable
migrate -database $DATABASE_URL -path migrations up
go run ./cmd/product-api

## Примеры
curl -s -XPOST :8080/products -H 'Content-Type: application/json' \
-d '{"name":"Phone","price_cents":99900}'

curl -s :8080/products/1
curl -s ':8080/products?limit=10&offset=0'