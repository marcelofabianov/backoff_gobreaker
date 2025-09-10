package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/marcelofabianov/play/fraud/service"
)

func main() {
	http.HandleFunc("/v1/fraud-check", service.FraudCheckHandler)
	fmt.Println("Starting anti-fraud service on :8081...")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
