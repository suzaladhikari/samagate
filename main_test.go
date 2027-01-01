package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestHandler(t *testing.T) {
	// Creating the fake request
	req := httptest.NewRequest(http.MethodPost, "/generate'", nil) // Creating a fake request
	rr := httptest.NewRecorder()
	requestHandler(rr, req)

	// Test 1: Checking if there is api or not
	if rr.Result().StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", rr.Result().StatusCode)
	}

	req = httptest.NewRequest(http.MethodPost, "/generate", nil) // Creating a fake request with an invalid api
	req.Header.Set("X-API-Key", "invalid123")
	rr = httptest.NewRecorder() // Passing the url to the request handler
	requestHandler(rr, req)
	// Test 2: What if the api is not in the database
	if rr.Result().StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", rr.Result().StatusCode)
	}

	// Media type error checking
	req = httptest.NewRequest(http.MethodPost, "/generate", nil)
	req.Header.Set("X-API-Key", "abc123")        // Valid api key
	req.Header.Set("Content-Type", "text/plain") // Giving the wrong media type
	rr = httptest.NewRecorder()
	requestHandler(rr, req)
	if rr.Result().StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("Expected 415, got %d", rr.Result().StatusCode)
	}

	// Content of the body checking, creating a http rquest with valid api key, valid content type
	// All the checks:
	badBodes := []io.Reader{
		nil,
		strings.NewReader(`{broken json}`),  // Broken Json check
		strings.NewReader(`{"prompt": ""}`), // No Prompt check
		strings.NewReader(`{"prompt": "` + strings.Repeat("a", 4001) + `"}`), // Exceeding prompt limit count

	}
	for _, body := range badBodes {
		req = httptest.NewRequest(http.MethodPost, "/generate", body)
		req.Header.Set("X-API-Key", "abc123")              // Valid api key
		req.Header.Set("Content-Type", "application/json") // Valid json file
		rr := httptest.NewRecorder()
		requestHandler(rr, req)
		if rr.Result().StatusCode != http.StatusBadRequest {
			t.Errorf("Expected 400, got %d", rr.Result().StatusCode)
		}
	}

}
