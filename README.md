# Project Orders REST API

A simple RESTful API written in Go for managing project orders. The service uses in-memory storage, basic input validation, meaningful JSON error responses, and API key authentication.

## Requirements

- Go 1.23+
- Optional: Docker

## Run locally

```bash
go run .
```

The API starts on `http://localhost:8080`.

All `/orders` endpoints require this header:

```bash
X-API-Key: dev-secret
```

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| POST | `/orders` | Create a new order |
| GET | `/orders/{id}` | Retrieve an order by ID |
| PUT | `/orders/{id}` | Update an order by ID |
| DELETE | `/orders/{id}` | Delete an order by ID |
| GET | `/orders` | List all orders, optionally filtered by status |
| GET | `/health` | Health check |

Valid statuses: `Pending`, `In Progress`, `Completed`.

Delivery date format: `YYYY-MM-DD`.

## Example requests

Create an order:

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -H "X-API-Key: dev-secret" \
  -d '{
    "clientName": "Acme Corp",
    "projectType": "Control Room Console",
    "status": "Pending",
    "deliveryDate": "2026-06-30"
  }'
```

Get order by ID:

```bash
curl -H "X-API-Key: dev-secret" http://localhost:8080/orders/1
```

List orders filtered by status:

```bash
curl -H "X-API-Key: dev-secret" "http://localhost:8080/orders?status=Pending"
```

Update an order:

```bash
curl -X PUT http://localhost:8080/orders/1 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: dev-secret" \
  -d '{
    "clientName": "Acme Corp",
    "projectType": "Control Room Console",
    "status": "In Progress",
    "deliveryDate": "2026-07-15"
  }'
```

Delete an order:

```bash
curl -X DELETE -H "X-API-Key: dev-secret" http://localhost:8080/orders/1
```

## Run tests

```bash
go test ./...
```

## Run with Docker

Build the image:

```bash
docker build -t project-orders-api .
```

Run the container:

```bash
docker run -p 8080:8080 project-orders-api
```

## Design notes

- `net/http` is used to keep the implementation simple and dependency-light.
- A `sync.RWMutex` protects the in-memory map for safe concurrent access.
- Input validation checks required fields, allowed order statuses, and delivery date format.
- Error responses use consistent JSON such as `{ "error": "message" }`.
- API key authentication is implemented with the `X-API-Key` header.
