package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

// The handler function for our mock endpoint.
func remoteOpenByIdHandler(w http.ResponseWriter, r *http.Request) {
	// Log the incoming request details.
	log.Println("--- Request Details ---")
	log.Printf("Method: %s", r.Method)
	log.Printf("URL: %s", r.URL.String())
	log.Printf("Headers: %v", r.Header)

	// Read the body (if any) and log it.
	body, err := io.ReadAll(r.Body)
	if err == nil {
		log.Printf("Body: %s", string(body))
	}
	defer r.Body.Close()
	log.Println("-----------------------")

	// We only want to handle POST requests.
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get the URL query parameters.
	queryParams := r.URL.Query()
	doorId := queryParams.Get("doorId")
	interval := queryParams.Get("interval")
	accessToken := queryParams.Get("access_token")

	// Validate that the required parameters are present.
	if doorId == "" || interval == "" || accessToken == "" {
		http.Error(w, "Missing required query parameters: doorId, interval, or access_token", http.StatusBadRequest)
		return
	}

	// Log the successfully parsed parameters.
	log.Printf("Successfully parsed parameters:")
	log.Printf("DoorId: %s", doorId)
	log.Printf("Interval: %s", interval)
	log.Printf("AccessToken: %s", accessToken)

	// Respond with a success status code (200 OK).
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "Request handled successfully")
}

func main() {
	// Register the handler function for the specific endpoint.
	http.HandleFunc("/api/door/remoteOpenById", remoteOpenByIdHandler)

	// Set up the server port.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	// Start the server and listen for incoming requests.
	log.Printf("Server is starting on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
