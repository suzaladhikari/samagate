package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Starting our api gateway checks
	// Creating a struct to store information about each users
	type Details struct {
		TokensBalance string
	}
	// 1. API KEY Authentication
	usersMap := make(map[string]Details)
	fmt.Println("Starting server on port 8000")

	err := http.ListenAndServe(":8000", nil) //Listen to the port 8000 it says

	if err != nil {
		fmt.Println("Server error:", err)
	}
}
