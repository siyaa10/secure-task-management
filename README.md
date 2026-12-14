# Secure Task Management System

## About the project

This project is a task management application built with a Go REST API, Angular frontend and PostgreSQL database. Users can register, log in and manage their tasks. Admin users can view and manage tasks across users.

## Technologies

- Backend: Go and Gin
- Database and ORM: PostgreSQL and Ent
- Frontend: Angular 22, TypeScript and SCSS
- Authentication: JWT
- Password security: bcrypt
- API testing: Postman

## Main features

- User registration and login
- Unique email validation and bcrypt password hashing
- JWT authentication for protected API requests
- Create, view, update and delete tasks
- Task statuses: Pending, In Progress and Completed
- User and Admin roles
- Backend checks to prevent users from accessing other users' tasks
- Admin access to tasks across users

## Project structure

```text
secure-task-management/
├── ent/                 # Ent client and schema
├── internal/            # Database, handlers, middleware and services
├── routes/              # API route definitions
├── frontend/            # Angular application
├── docs/
│   └── API_DOCUMENTATION.md
├── postman/
│   └── SecureTask-Management-Week7.postman_collection.json
├── screenshots(evidence)/
├── main.go
├── go.mod
├── go.sum
└── README.md
```

## Requirements

Install Go, PostgreSQL, Node.js and npm. Postman can be used to run the API requests in the supplied collection.

## Database setup

1. Start PostgreSQL.
2. Create a database named `secure_task_management`.

```sql
CREATE DATABASE secure_task_management;
```

3. From the project root, set the connection string and JWT secret in PowerShell. Replace the example password and secret with your own values.

```powershell
$env:DATABASE_URL = "postgres://postgres:YOUR_PASSWORD@localhost:5432/secure_task_management?sslmode=disable"
$env:JWT_SECRET = "YOUR_LONG_RANDOM_SECRET"
```

The User and Task schemas are defined in `ent/schema`. When the backend starts, Ent creates the required tables and relationships automatically. No separate SQL migration needs to be run for a fresh database.

## Run the application

**Backend** — open PowerShell in the project root, set the two environment variables above, then run:

```powershell
go mod tidy
go run .
```

The API runs at `http://localhost:8080`.

**Frontend** — open a second terminal:

```powershell
cd frontend
npm install
npm start
```

The Angular application runs at `http://localhost:4200`.

## User roles

- **User:** can create tasks and view, update or delete only their own tasks.
- **Admin:** can view all tasks and manage tasks across users.

New accounts receive the `user` role by default. To make an account an Admin for local testing, register it first and run the following query in pgAdmin, using that account's email:

```sql
UPDATE users SET role = 'admin' WHERE email = 'admin@example.com';
```

Log out and log in again so a new JWT is issued with the Admin role.

## API and testing

The API endpoints, sample request bodies and response examples are listed in `docs/API_DOCUMENTATION.md`. The Postman collection is in `postman/`. Import it into Postman and set the demo account passwords in the collection variables before running the requests.

Screenshots of the Angular application and Postman responses are saved in `screenshots(evidence)/`.

## Submission contents

This project includes the application source code, Ent database schema and automatic migration, API documentation, Postman collection, screenshots/evidence and this README with setup and run instructions.
