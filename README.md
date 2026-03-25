# Lab 7 – University Database API (Go + PostgreSQL)

## Author
Vance Petillo

---

## Description

This project implements a REST API for a university system using Go and PostgreSQL.  
The application manages students and courses and demonstrates the use of SQL migrations, database operations, and code refactoring.

---

## Database Setup

Database Name:
university

Database User:
university_user

Password:
password123

---

## Technologies Used

- Go (Golang)
- PostgreSQL
- SQL Migrations (golang-migrate)
- Git & GitHub

---

## Project Structure

cmd/api/
    main.go
    db.go
    students.go
    courses.go
    helpers.go
    models.go

migrations/
    000001_create_students_table
    000002_create_courses_table

---

## Migrations

migrate -path=./migrations -database="postgres://university_user:password123@localhost/university?sslmode=disable" up

---

## Running the Application

go run ./cmd/api

Server runs on:
http://localhost:4000

---

## Endpoints

GET /students  
GET /students/{id}  
POST /students  
PUT /students/{id}  
DELETE /students/{id}  

GET /courses  

---

## Notes

- A dedicated database user was created instead of using the default postgres user.
- SQL migrations are used to manage database schema changes.