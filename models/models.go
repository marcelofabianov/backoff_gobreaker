package models

import (
	"time"
)

type Order struct {
	ID        int
	Status    string
	CreatedAt time.Time
}

type FraudCheckRequest struct {
	OrderID int `json:"order_id"`
}

type FraudCheckResponse struct {
	IsFraudulent bool   `json:"is_fraudulent"`
	Message      string `json:"message"`
}
