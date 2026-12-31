package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Starting our api gateway checks
	// Creating a struct to store information about each users
	type Details struct {
		TokensBalance int
	}
	// 1. API KEY Authentication
	usersMap := map[string]Details{
		"user1": {TokensBalance: 1000},
		"user2": {TokensBalance: 500},
		"user3": {TokensBalance: 100},
	}

	fmt.Println("Starting server on port 8000")

	err := http.ListenAndServe(":8000", nil) //Listen to the port 8000 it says

	if err != nil {
		fmt.Println("Server error:", err)
	}
}
