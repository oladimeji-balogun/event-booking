# event-booking

A REST API for creating events and registering for them, written in Go while learning the
language. It uses [Gin](https://gin-gonic.com/) for HTTP, SQLite for storage, bcrypt for
password hashing and JWT for authentication.

## Endpoints

| Method | Path | Auth | What it does |
|---|---|---|---|
| `POST` | `/signup` | | Create a user |
| `POST` | `/login` | | Log in and receive a JWT |
| `GET` | `/events` | | List events |
| `GET` | `/events/:id` | | Get one event |
| `POST` | `/events` | JWT | Create an event |
| `PUT` | `/events/:id` | JWT | Update an event |
| `DELETE` | `/events/:id` | JWT | Delete an event |
| `POST` | `/events/:id/register` | JWT | Register for an event |
| `POST` | `/events/:id/cancel` | JWT | Cancel a registration |
| `GET` | `/greet` | | Health check |

## Run

```bash
go run .
```

The server listens on `:8080` and creates a local SQLite database, `app.db`, on first run.
Example requests are in `api-test/` (`.http` files for the VS Code REST Client or JetBrains
HTTP client), and a Postman workspace is in `postman/`.

## Notes

- This is a learning project, not a production service.
- The JWT signing key is hard-coded in `utils/jwt.go` for local development. Read it from an
  environment variable before deploying anywhere.
