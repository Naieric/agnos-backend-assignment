# Agnos Backend Assignment

This project is a backend API developed as part of the Agnos back-end developer assignment.
The system provides authentication for hospital staff and allows authorized staff members to search patient records within their hospital.

The API is built using **Go**, the **Gin** web framework, and **PostgreSQL** as the database.
The project is containerized using **Docker Compose** with **Nginx** acting as a reverse proxy.

---

# Features

* Staff authentication using JWT
* Secure middleware for protected routes
* Patient search functionality with multiple query parameters
* PostgreSQL database integration
* Unit tests for handler logic and authentication
* Dockerized environment with Nginx reverse proxy

---

# Tech Stack

* Go
* Gin Web Framework
* PostgreSQL
* JWT Authentication
* pgx PostgreSQL driver
* Docker
* Nginx

---

# Project Structure

```
cmd/
  server/            Application entry point

internal/
  database/          Database configuration and PostgreSQL connection setup
  handlers/          HTTP API handlers for staff and patient endpoints, including unit tests
  middleware/        JWT authentication middleware
  models/            Data models used by the application
  utils/             Helper utilities such as JWT generation

Dockerfile
docker-compose.yml
nginx.conf

go.mod
go.sum
README.md
```

---

# System Architecture

```
Client
   ↓
Nginx (Reverse Proxy)
   ↓
Go API Server (Gin)
   ↓
PostgreSQL Database
```

---

# API Endpoints

## Staff Login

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

## Search Patient

Search for patients within the staff's hospital.

```
GET /api/patient/search
```

Query Parameters

* national_id
* passport_id
* first_name
* last_name

Example

```
GET /api/patient/search?first_name=John
```

Authorization header required

```
Authorization: Bearer <JWT_TOKEN>
```

---

# Running the Project (Docker)

The easiest way to run the project is with Docker Compose.

```
docker compose up --build
```

Services included:

* PostgreSQL database
* Go backend service
* Nginx reverse proxy

After startup the API will be available at:

```
http://localhost
```

---

# Running Locally (Without Docker)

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

# Running Tests

Run unit tests with:

```
go test ./internal/handlers -v
```

---

# Database

The system contains three main entities:

* Hospital
* Staff
* Patient

Each hospital can have multiple staff members and patients.
Staff authentication is required to access patient data, and search results are restricted to the staff's hospital.

---

# Notes

* JWT middleware ensures only authenticated staff can access patient endpoints
* Patient search supports flexible filtering with partial name matching
* Database queries use parameterized statements to prevent SQL injection
* The project is designed with a modular structure for maintainability

---

# Assignment Note

The original assignment description provided by **Agnos Health Co., Ltd.** is proprietary and therefore not included in this repository.
This repository only contains the implementation created for the assignment.

---

# Author

Backend assignment implementation using Go, Gin, PostgreSQL, and Docker.
