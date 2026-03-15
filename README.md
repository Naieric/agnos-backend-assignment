# Agnos Backend Assignment

This project is a backend API developed as part of the Agnos back-end developer assignment.
The system provides authentication for hospital staff and allows authorized staff members to search patient records within their hospital.

The API is built using **Go** with the **Gin** web framework and **PostgreSQL** as the database.

---

## Features

- Staff authentication using JWT
- Secure middleware for protected routes
- Patient search functionality with multiple query parameters
- PostgreSQL database integration
- Unit tests for handler logic and authentication

---

## Tech Stack

- Go
- Gin Web Framework
- PostgreSQL
- JWT Authentication
- pgx PostgreSQL driver

---

## Project Structure

```
internal/
  database/       Database configuration and PostgreSQL connection setup
  handlers/       HTTP API handlers for staff and patient endpoints, including unit tests
  middleware/     JWT authentication middleware
  models/         Data models used by the application
  utils/          Helper utilities such as JWT generation

cmd/
  server/         Application entry point

.env              Environment configuration
go.mod            Go module dependencies
```

---

## API Endpoints

### Staff Login

Authenticate staff and generate a JWT token.

```
POST /api/staff/login
```

Request body

```
{
  "email": "staff@example.com",
  "password": "password123"
}
```

Response

```
{
  "token": "JWT_TOKEN"
}
```

---

### Search Patient

Search for patients within the staff's hospital.

```
GET /api/patient/search
```

Query Parameters

- national_id
- passport_id
- first_name
- last_name

Example

```
GET /api/patient/search?first_name=John
```

Authorization header required

```
Authorization: Bearer <JWT_TOKEN>
```

---

## Running the Project

### 1. Install dependencies

```
go mod tidy
```

### 2. Configure environment variables

Create a `.env` file

```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=agnos
JWT_SECRET=your_secret
```

### 3. Run the server

```
go run cmd/server/main.go
```

---

## Running Tests

Run unit tests with:

```
go test ./internal/handlers -v
```

---

## Database

The system uses three main entities:

- Hospital
- Staff
- Patient

Each hospital can have multiple staff members and patients.
Staff authentication is required to access patient data, and search results are restricted to the staff's hospital.

---

## Notes

- JWT middleware ensures only authenticated staff can access patient endpoints.
- Patient search supports flexible filtering with partial name matching.
- Database queries are parameterized to prevent SQL injection.

---

## Author

Backend assignment implementation using Go and PostgreSQL.
"# agnos-backend-assignment" 
