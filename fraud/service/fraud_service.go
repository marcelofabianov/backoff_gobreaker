package service

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type FraudCheckRequest struct {
	OrderID int `json:"order_id"`
}

type FraudCheckResponse struct {
	IsFraudulent bool   `json:"is_fraudulent"`
	Message      string `json:"message"`
}

func FraudCheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var req FraudCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	log.Printf("Received fraud check request for OrderID: %d", req.OrderID)

	if req.OrderID%2 != 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(FraudCheckResponse{
			IsFraudulent: false,
			Message:      "Simulated internal server error",
		})
		log.Printf("Responded with a 500 error for OrderID %d", req.OrderID)
		return
	}

	if req.OrderID == 13 {
		log.Printf("Simulating 5-second delay for OrderID %d", req.OrderID)
		time.Sleep(5 * time.Second)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(FraudCheckResponse{
		IsFraudulent: false,
		Message:      fmt.Sprintf("Order %d is not fraudulent", req.OrderID),
	})
	log.Printf("Responded with 200 OK for OrderID %d", req.OrderID)
}
