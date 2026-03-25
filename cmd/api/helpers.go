package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type envelope map[string]any

func (app *application) writeJSON(w http.ResponseWriter, status int, data envelope, headers http.Header) error {
	js, err := json.Marshal(data)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)
	return nil
}

func (app *application) serverError(w http.ResponseWriter, err error) {
	log.Println(err)
	app.writeJSON(w, http.StatusInternalServerError, envelope{"error": "server error"}, nil)
}