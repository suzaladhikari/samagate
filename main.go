package main

import (
	"fmt"
	"net/http"
)

// What infomration of each users will be stored
type Details struct {
	name          string
	TokensBalance int
}

// Usersmap to store user information
var usersMap = map[string]Details{
	"abc123":     {name: "user1", TokensBalance: 1000},
	"peter123":   {name: "user2", TokensBalance: 500},
	"micheal123": {name: "user3", TokensBalance: 100},
}

func requestHandler(w http.ResponseWriter, r *http.Request) {
	// Checking if the requesting user is registered or not
	api := r.Header.Get("X-API-Key")
	user, exists := usersMap[api]
	// Using switch cases to implement the whole api authentication
	switch {
	case api == "":
		http.Error(w, "Missing API", http.StatusUnauthorized)
	case !exists:
		http.Error(w, "You are not a registered user", http.StatusUnauthorized)
	default:
		fmt.Fprintf(w, "Succuessful %s had %d Tokens left", user.name, user.TokensBalance)
	}

	// Check 2: If the given request is valid or not
	switch {
	case r.Method != http.MethodPost:
		http.Error(w, "")
	}
}

// API Gateway
func main() {

	// 1. Authenticating the user's API
	http.HandleFunc("POST /generate", requestHandler)
	fmt.Println("Starting server on port 8000")

	err := http.ListenAndServe(":8000", nil) //Listen to the port 8000 it says

	if err != nil {
		fmt.Println("Server error:", err)
	}
}
