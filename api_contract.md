# Get Health

```bash
GET /healthz
```

# Customers API

```bash
POST   /api/v1/customers
GET    /api/v1/customers?q=&page=1&per_page=20
GET    /api/v1/customers/{id}
PUT    /api/v1/customers/{id}
DELETE /api/v1/customers/{id}
```

# Family per Customer API

```Bash
POST   /api/v1/customers/{customer_id}/families
GET    /api/v1/customers/{customer_id}/families?page=1&per_page=20
GET    /api/v1/customers/{customer_id}/families/{id}
PUT    /api/v1/customers/{customer_id}/families/{id}
DELETE /api/v1/customers/{customer_id}/families/{id}
```

## 1. Create Customer

```bash
POST /api/v1/customers
X-API-Key: super-secret-key
Content-Type: application/json

{
  "nationality_id": 1,
  "name": "John Doe",
  "dob": "1990-06-10",
  "phone_number": "+6281234567890",
  "email": "john.doe@example.com"
}
```

Response

```json
{ "id": 123 }
```

## 2. List Customers (pagination)

```bash
GET /api/v1/customers?page=2&per_page=10
X-API-Key: super-secret-key
```

Response

```json
{
  "data": [
    {
      "nationality_id": 1,
      "name": "John Doe",
      "dob": "1990-06-10",
      "phone_number": "+6281234567890",
      "email": "john.doe@example.com"
    }
  ],
  "meta": { "total": 42, "page": 2, "per_page": 10 }
}
```
