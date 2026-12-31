package main

import (
	"fmt"
	"net/http"
)

// What infomration of each users will be stored
type Details struct {
	ApiKey        string
	TokensBalance int
}

// Usersmap to store user information
var usersMap = map[string]Details{
	"user1": {ApiKey: "abc123", TokensBalance: 1000},
	"user2": {ApiKey: "peter123", TokensBalance: 500},
	"user3": {ApiKey: "micheal123", TokensBalance: 100},
}

func requestHandler(w http.ResponseWriter, r *http.Request) {
	// Checking if the requesting user is registered or not
	name := r.Header.Get("X-API-Key")
	user, exists := usersMap[name]
	// Using switch cases to implement the whole api authentication
	switch {
	case name == "":
		http.Error(w, "Missing 'name' parameter", http.StatusBadRequest)
	case !exists:
		http.Error(w, "You are not a registered user", http.StatusUnauthorized)
	default:
		fmt.Fprintf(w, "Succuessful %s had %d Tokens left", name, user.TokensBalance)
	}
}
func main() {

	// 1. Authenticating the user's API
	http.HandleFunc("POST /generate", requestHandler)
	fmt.Println("Starting server on port 8000")

	err := http.ListenAndServe(":8000", nil) //Listen to the port 8000 it says

	if err != nil {
		fmt.Println("Server error:", err)
	}
}
