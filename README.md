# Delivery zones

[![Tests](https://github.com/muimsd/laravel-postgis-go-demo/actions/workflows/tests.yml/badge.svg)](https://github.com/muimsd/laravel-postgis-go-demo/actions/workflows/tests.yml)

A shop for Kruste, a made-up bakery in Berlin whose branches deliver by bike. It's a complete application for [Laravel Go](https://laravel.com/go) on [PostGIS for Laravel Go](https://github.com/muimsd/laravel-postgis-go).

- **Customers** click their street on a map, see which branches deliver there, for how much and how busy they are, and order.
- **Staff** draw the areas that each branch delivers to, handle orders, and see where people asked for delivery but nobody rides.

![The staff's demand map: delivery zones around four branches in Berlin, and red dots where people asked for delivery but no zone covers them](.github/demand-map.webp)

## Run it

You need Go 1.27, Node.js and Docker.

```shell
git clone https://github.com/muimsd/laravel-postgis-go-demo.git
cd laravel-postgis-go-demo
cp .env.example .env
docker compose up -d --wait
npm install && npm run build
go run . key:generate
go run . migrate
go run . db:seed
go run . serve
```

Open http://localhost:8000. Staff log in as `staff@example.com` with the password `password`, which are only for this demo data.

The background map comes from [OpenFreeMap](https://openfreemap.org), so it needs an internet connection.

## Where the spatial parts are

| Question | Code | Uses |
| --- | --- | --- |
| Who delivers here, and how far away are they? | [`actions/delivery.go`](actions/delivery.go) | `Covers`, `Distance`, `ByDistance` |
| Which branch is nearest? | [`actions/delivery.go`](actions/delivery.go) | `Nearest`, `Select` |
| Where does nobody deliver? | [`actions/delivery.go`](actions/delivery.go), [`handlers/demand`](handlers/demand/demand.go) | `Covers` between two tables, `TileLayer` |
| How large is a zone, how much of it is shared, and who is just outside? | [`handlers/zones`](handlers/zones/zones.go) | `Area`, `Intersects`, `DWithin`, `Func` |
| Is this drawing a usable area? | [`handlers/zones`](handlers/zones/zones.go) | `Input[Polygon]`, `Valid` |
| What do the tables look like? | [`database/migrations`](database/migrations/2026_12_25_000000_create_delivery_tables.go) | `SetColumnTypes`, `CreateBoundsIndex` |

A lookup is stored to the nearest 100 metres or so, so that the demand map doesn't identify anyone's home. An order keeps the exact place.

## Test it

```shell
go test ./...
npm run check
```

The tests make their own databases on the same server.

## Limits

There's no payment and no opening hours. Staff need a mouse to draw a zone, and branches and products are only in the seeder.
