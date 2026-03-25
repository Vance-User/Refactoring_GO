package main

import (
	"log"
	"net/http"
)

func main() {
	dsn := "postgres://university_user:password123@localhost:5432/university?sslmode=disable"

	db, err := openDB(dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := &application{db: db}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /students", app.listStudents)
	mux.HandleFunc("GET /courses", app.listCourses)

	log.Println("Server running on :4000")
	log.Fatal(http.ListenAndServe(":4000", mux))
}