package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestHandler(t *testing.T) {
	// Creating the fake request
	req := httptest.NewRequest(http.MethodGet, "/generate'", nil) // Creating a fake request
	rr := httptest.NewRecorder()
	requestHandler(rr, req)

	// Test 1: Checking if there is api or not
	if rr.Result().StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", rr.Result().StatusCode)
	}

	req = httptest.NewRequest(http.MethodGet, "/generate", nil) // Creating a fake request with an invalid api
	req.Header.Set("X-API-Key", "invalid123")
	rr = httptest.NewRecorder() // Passing the url to the request handler
	requestHandler(rr, req)
	// Test 2: What if the api is not in the database
	if rr.Result().StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", rr.Result().StatusCode)
	}
}
