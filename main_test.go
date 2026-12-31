package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestrequestHandler(t *testing.T) {
	// Creating the fake request
	req := httptest.NewRequest(http.MethodGet, "/X-API-Key=abc123", nil) // Creating a fake request
	rr := httptest.NewRecorder()
	requestHandler(rr, req)

}
