package main

import (
	"fmt"
	"net/http"
)

func requestHandler(w http.ResponseWriter, r *http.Request) {
	// Checking if the requesting user is registered or not
}
func main() {
	// What infomration of each users will be stored
	type Details struct {
		TokensBalance int
	}
	// Usersmap to store user information
	usersMap := map[string]Details{
		"user1": {TokensBalance: 1000},
		"user2": {TokensBalance: 500},
		"user3": {TokensBalance: 100},
	}

	// 1. Authenticating the user's API
	http.HandleFunc("POST /generate", requestHandler)
	fmt.Println("Starting server on port 8000")

	err := http.ListenAndServe(":8000", nil) //Listen to the port 8000 it says

	if err != nil {
		fmt.Println("Server error:", err)
	}
}
