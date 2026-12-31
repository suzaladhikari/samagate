package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestrequestHandler(t *testing.T) {
	// Creating the fake request
	req := httptest.NewRequest(http.MethodGet, "/X-API-Key=''", nil) // Creating a fake request
	rr := httptest.NewRecorder()
	requestHandler(rr, req)

	// Test 1: Checking if there is api or not
	if rr.Result().StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", rr.Result().StatusCode)
	}

	req = httptest.NewRequest(http.MethodGet, "/X-API-Key='invalid123'", nil) // Creating a fake request with an invalid api
	// Test 2: What if the api is not in the database
	if rr.Result().StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", rr.Result().StatusCode)
	}
}
