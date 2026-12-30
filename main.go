package main

import (
	"fmt"
	"net/http"
)

// What is HTTP : the communication between the client and the server is done through HTTP protocol
// A standard Url is a single string that packs protocol, host, port, and th path
// For example : http://localhost:8000/api/items?sort=asc
// Protocol: http://
// Host: localhost, port: :8000

func helloHandler(w http.ResponseWriter, r *http.Request) {
	// Here r contains everything that the client sends
	name := r.URL.Query().Get("name") // From the client send information we are parsing the name
	if name == "" {
		name = "World" //If no name is provided then we suse World
	}
	// 2. Now we write down the header and send back the response
	w.Header().Set("Content-Type", "text/plain") // This is the type of information we will be sending back
	w.WriteHeader(http.StatusOK)                 // The request was accepted
	fmt.Fprintf(w, "Hello, %s!", name)           // And this was the response
}
