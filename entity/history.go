package entity

import "time"

type History struct {
	ID         string    `json:"id"`
	CustomerID string    `json:"customer_id"`
	MerchantID string    `json:"merchant_id"`
	Action     string    `json:"action"`
	Amount     int    `json:"amount,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
