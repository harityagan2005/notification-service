package main

import (
	"encoding/json"
	"net/http"
	"log"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "UP",
			"service": "notification-service",
		})
	})

	http.HandleFunc("/readiness", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "READY"})
	})

	log.Println("Starting service on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
