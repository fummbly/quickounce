// Package json adapters for using json
package json

import (
	"encoding/json"
	"log"
	"net/http"
)

// RespondWithError function to respond with error in JSON
func RespondWithError(w http.ResponseWriter, code int, msg string, err error) {
	if err != nil {
		// if the error is not nil log error in console
		log.Println(err)
	}
	if code > 499 {
		// if the code is a server code(500) log in console
		log.Printf("Responding with 5XX error: %s\n", msg)
	}
	// JSON type struct for responding
	type errorResponse struct {
		Error string `json:"error"`
	}
	// Resonpond with JSON with error payload
	RespondWithJSON(w, code, errorResponse{
		Error: msg,
	})
}

// RespondWithJSON function to respond with JSON to http response writter
func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	// set header for content to be JSON
	w.Header().Set("Content-type", "application/json")
	// create JSON data from payload
	dat, err := json.Marshal(payload)
	// if there was a problem creating JSON log error and return with 500
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}
	// write to header the status code of response
	w.WriteHeader(code)
	// write data to the body of response
	w.Write(dat)
}
