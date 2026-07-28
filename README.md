# restAPI# REST API with Go

A RESTful API built with Go, Gin and SQLite. The project provides user authentication and complete event management through REST endpoints.

## Features

- User registration
- User authentication
- JWT authentication
- Password hashing with bcrypt
- Authorization middleware
- Create events
- Update events
- Delete events
- List all events
- Retrieve a single event
- Register for an event
- Cancel event registration
- SQLite database
- Request validation

## Technologies

- Go
- Gin
- SQLite
- JWT
- bcrypt

## Project Structure

RESTAPI/
├── api-test/
│   ├── cancel-registration.http
│   ├── create-event.http
│   ├── create-user.http
│   ├── delete-event.http
│   ├── get-events.http
│   ├── get-single-event.http
│   ├── login.http
│   ├── register.http
│   └── update-events.http
├── db/
│   └── db.go
├── middlewares/
│   └── auth.go
├── models/
│   ├── event.go
│   └── user.go
├── routes/
│   ├── events.go
│   ├── register.go
│   ├── routes.go
│   └── users.go
├── utils/
│   ├── hash.go
│   └── jwt.go
├── api.db
├── go.mod
├── go.sum
├── main.go
└── README.md
restAPI/
├── api-test/
│   ├── create-event.http
│   ├── create-user.http
│   ├── delete-event.http
│   ├── get-events.http
│   ├── get-single-event.http
│   ├── update-events.http
│   └── signup.http
│
├── db/
│   └── db.go
│
├── models/
│   ├── event.go
│   └── user.go
│
├── routes/
│   ├── events.go
│   ├── routes.go
│   └── users.go
│
├── utils/
│   └── hash.go
│
├── main.go
├── go.mod
└── go.sum