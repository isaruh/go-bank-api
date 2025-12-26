package model

type PaymentResponse struct {
	ID string `json:"id"`
	CustomerID string `json:"customer_id"`
	MerchantID string `json:"merchant_id"`
	Action string `json:"action"`
	Amount string `json:"amount"`
	CreatedAt string `json:"created_at"`
}