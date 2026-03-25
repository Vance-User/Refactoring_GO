package main

import (
	"context"
	"net/http"
	"time"
)

func (app *application) listStudents(w http.ResponseWriter, r *http.Request) {

	query := `
		SELECT id, name, programme, year
		FROM students
		ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var students []Student

	for rows.Next() {
		var s Student
		err := rows.Scan(&s.ID, &s.Name, &s.Programme, &s.Year)
		if err != nil {
			app.serverError(w, err)
			return
		}
		students = append(students, s)
	}

	app.writeJSON(w, http.StatusOK, envelope{"students": students}, nil)
}