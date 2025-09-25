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
	// 🔔 A new request has arrived!
	log.Println("--- 🚀 NEW INCOMING REQUEST 🚀 ---")
	log.Printf("Method: %s", r.Method)
	log.Printf("URL: %s", r.URL.String())
	log.Printf("Headers: %v", r.Header)

	// Read the body (if any) and log it.
	body, err := io.ReadAll(r.Body)
	if err == nil {
		log.Printf("Body: %s", string(body))
	}
	defer r.Body.Close()
	log.Println("---------------------------------")

	// We only want to handle POST requests.
	if r.Method != http.MethodPost {
		// ❌ Error: Method Not Allowed
		log.Printf("❌ ERROR: Received a %s request, but only POST is allowed!", r.Method)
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
		// 🚨 Warning: Missing Parameters
		log.Println("🚨 WARNING: Missing one or more required query parameters!")
		log.Printf("doorId: %s, interval: %s, access_token: %s", doorId, interval, accessToken)
		http.Error(w, "Missing required query parameters: doorId, interval, or access_token", http.StatusBadRequest)
		return
	}

	// Log the successfully parsed parameters.
	// ✅ Success!
	log.Println("✅ SUCCESS! A valid request to open the door was received.")
	log.Printf("🚪 Door ID: %s", doorId)
	log.Printf("⏳ Open Duration (seconds): %s", interval)
	log.Printf("🔑 Access Token: %s", accessToken)
	log.Println("---------------------------------")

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
	// 🟢 Server starting!
	log.Printf("🟢 Server is now live and listening on port %s", port)
	log.Println("Ready to handle door open requests!")
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		// 💥 Fatal Error
		log.Fatalf("💥 FATAL ERROR: Server failed to start! Reason: %v", err)
	}
}
