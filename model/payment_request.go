package model

type PaymentRequest struct {
	MerchantID string `json:"merchant_id"`
	Amount int `json:"amount"`
}