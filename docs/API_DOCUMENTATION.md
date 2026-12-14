# API Documentation – Secure Task Management

**Base URL:** `http://localhost:8080`  
**Format:** JSON  
**Authentication:** JWT Bearer token for protected endpoints

## 1. Authentication

### Register a user

`POST /api/auth/register`  
No token is required.

**Request body**

```json
{
  "name": "Example User",
  "email": "user@example.com",
  "password": "ExamplePass#2026"
}
```

**Success – 201 Created**

```json
{
  "message": "User registered successfully",
  "user": {
    "id": 12,
    "name": "Example User",
    "email": "user@example.com",
    "role": "user"
  }
}
```

A new account is assigned the `user` role. Email addresses must be unique and passwords must contain at least 8 characters.

### Login

`POST /api/auth/login`  
No token is required.

**Request body**

```json
{
  "email": "user@example.com",
  "password": "ExamplePass#2026"
}
```

**Success – 200 OK**

```json
{
  "message": "Login successful",
  "token": "<JWT_TOKEN>",
  "expires_at": "<expiry-time>"
}
```

Use the returned token for protected requests:

```http
Authorization: Bearer <JWT_TOKEN>
```

## 2. Task endpoints

All task endpoints require a valid JWT. The task creator is taken from the authenticated user; it is not supplied in the request body.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/tasks` | Create a task |
| GET | `/api/tasks` | List tasks the signed-in user can access |
| GET | `/api/tasks/{id}` | Get one task |
| PUT | `/api/tasks/{id}` | Update a task |
| DELETE | `/api/tasks/{id}` | Delete a task |

**Create task – `POST /api/tasks`**

```json
{
  "title": "Prepare project documentation",
  "description": "Write the project documentation.",
  "status": "Pending"
}
```

Allowed statuses are `Pending`, `In Progress` and `Completed`. If status is not supplied during creation, it defaults to `Pending`.

**Example task response – 201 Created (also used for task retrieval/update)**

```json
{
  "id": 25,
  "title": "Prepare project documentation",
  "description": "Write the project documentation.",
  "status": "Pending",
  "created_by": 12,
  "created_at": "2026-12-14T10:30:00Z"
}
```

**Update task – `PUT /api/tasks/{id}`**

```json
{
  "title": "Updated task title",
  "description": "Updated task description.",
  "status": "In Progress"
}
```

A successful update returns `200 OK` and the updated task. A successful delete returns `200 OK`:

```json
{
  "message": "Task deleted successfully"
}
```

## 3. Admin endpoint

| Method | Endpoint | Access |
|---|---|---|
| GET | `/api/admin/tasks` | Admin only – lists tasks across users |

The endpoint requires a valid Admin JWT. A normal user receives `403 Forbidden`. Admins can also create, view, update and delete tasks using the `/api/tasks` endpoints.

## 4. Roles and access

| Action | User | Admin |
|---|---|---|
| Create a task | Yes | Yes |
| View task list | Own tasks | All tasks |
| View, update or delete by ID | Own tasks only | Any task |
| Access `/api/admin/tasks` | No | Yes |

These checks are performed by the backend using the user's role and task ownership.

## 5. Common status codes

| Code | Meaning |
|---|---|
| `200 OK` | Request completed successfully |
| `201 Created` | User or task created |
| `400 Bad Request` | Missing or invalid request data, task ID or status |
| `401 Unauthorized` | Invalid login, missing token, invalid token or expired token |
| `403 Forbidden` | User does not own the task or does not have the Admin role |
| `404 Not Found` | Task does not exist |
| `409 Conflict` | Email is already registered |
| `500 Internal Server Error` | Unexpected server error |

## 6. Postman tests

Import `postman/SecureTask-Management-Week7.postman_collection.json` into Postman. Set the local demo account passwords in the collection variables and run the login requests to obtain tokens. The collection contains requests for registration, duplicate registration, login, invalid credentials, missing/invalid tokens, task operations, User A/User B ownership checks and Admin access.

Do not include real passwords or JWT tokens in screenshots or in the exported collection.
