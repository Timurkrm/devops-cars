#!/usr/bin/env bash
set -eu
url="http://127.0.0.1:${APP_PORT:-8080}"
post(){ curl -fsS -H 'Content-Type: application/json' -d "$2" "$url/$1"; }
id(){ sed -n 's/.*"id":"\([^"]*\)".*/\1/p'; }
car=$(post cars '{"brand":"Lada","model":"Vesta","year":2021,"price":900000}' | id)
test -n "$car"
echo "Car $car"
curl -fsS "$url/cars/$car"
curl -fsS -X PATCH "$url/cars/$car/sold"
curl -fsS "$url/cars/$car" | grep '"sold":true'
order=$(post orders '{"customer_id":"C1","restaurant_id":"R2"}' | id)
test -n "$order"
echo "Order $order"
curl -fsS "$url/orders/$order"
curl -fsS -X PATCH -H 'Content-Type: application/json' -d '{"status":"Completed"}' "$url/orders/$order/status"
curl -fsS "$url/orders/$order" | grep 'Completed'
if command -v grpcurl >/dev/null; then
 grpcurl -plaintext -d "{\"id\":\"$car\"}" 127.0.0.1:9090 cars.Cars/GetByID
fi
