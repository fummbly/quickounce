package json

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Test JSON data struct
type TestData struct {
	Username string `json:"username"`
	Text     string `json:"text"`
}

// Test for RespondWithJSON fucntion
func TestResondWithJSON(t *testing.T) {
	// expected output
	expected := `{"username":"testusername","text":"test text"}`
	// create simulated response writer
	w := httptest.NewRecorder()
	// respond with JSON
	RespondWithJSON(w, http.StatusOK, TestData{
		Username: "testusername",
		Text:     "test text",
	})

	// Get result data
	res := w.Result()
	defer res.Body.Close()

	// read all data from result body
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// if data does not equal expected raise error
	if string(data) != expected {
		t.Errorf("Expected result to be %s, got %s", expected, string(data))
	}
}

func TestResondWithError(t *testing.T) {
	// expected output
	expected := `{"error":"test error response"}`
	// create simulated response writer
	w := httptest.NewRecorder()
	// respond with error
	RespondWithError(w, http.StatusInternalServerError, "test error response", errors.New("test error"))

	// Get result data
	res := w.Result()
	defer res.Body.Close()

	// read all data from result body
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("Error: %v", err)
	}

	// if data does not equal expected raise error
	if string(data) != expected {
		t.Errorf("Expected result to be %s, got %s", expected, string(data))
	}
}
