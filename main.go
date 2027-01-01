package main

import (
	"encoding/json"
	"fmt"
	"mime" // It is the library that takes the messay raw haeder string and splits into three clean pieces mentioned below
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
	}
	// Check: Content Type validation: It must be applicaiton/json so that the go handler does not waste time or fail parsing the wrong format
	contentType := r.Header.Get("Content-Type")
	mediaType, _, error := mime.ParseMediaType(contentType) // Getting the parsed information about the Header
	if error != nil || mediaType != "application/json" {    // Here error is checked because it checks if there occured any error while parsing, and mediaType application/json means the type of format we want the media type to be
		http.Error(w, "Content must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	fmt.Fprintf(w, "Succuessful %s had %d Tokens left", user.name, user.TokensBalance) // Default
	// Checking if the given body has the valid prompt of the json or not
	var payload struct {
		Prompt string `json:"prompt"` // accept the prompt as the lower case
	}

	// Decoding the body
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, "Invalid JSON type", http.StatusBadRequest)
		return
	}

	// Checking if the length of the given body is within the range, the range can differ
	userPrompt := payload.Prompt // This has the information of the prompt of the http.Request
	if len(userPrompt) == 0 || len(userPrompt) > 4000 {
		http.Error(w, "Prompt must be between 1 and 4000 characters", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, " Prompt Received: %s ", payload.Prompt)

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
