# API Documentation

Base URL: `/api/v1`

## Activities

### Record Activity
`POST /activities`

Records a new carbon footprint activity.

**Headers**
- `Authorization`: `Bearer <token>`

**Request Body**
```json
{
  "user_id": "string (uuid)",
  "type": "string (enum: car_travel, flight, public_transport)",
  "distance": "number (positive)"
}
```

**Response (201 Created)**
```json
{
  "status": "activity recorded"
}
```

**Errors**
- `400 Bad Request`: Validation failure.
- `401 Unauthorized`: Invalid or missing token.
- `429 Too Many Requests`: Rate limit exceeded.

## Authentication
(TODO: Add login/signup endpoints documentation when implemented)
