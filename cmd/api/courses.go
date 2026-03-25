package main

import (
	"context"
	"net/http"
	"time"
)

func (app *application) listCourses(w http.ResponseWriter, r *http.Request) {

	query := `
		SELECT id, code, title, credits
		FROM courses
		ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var courses []Course

	for rows.Next() {
		var c Course
		err := rows.Scan(&c.ID, &c.Code, &c.Title, &c.Credits)
		if err != nil {
			app.serverError(w, err)
			return
		}
		courses = append(courses, c)
	}

	app.writeJSON(w, http.StatusOK, envelope{"courses": courses}, nil)
}