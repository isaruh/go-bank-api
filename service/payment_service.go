package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/isaruh/go-bank-api/entity"
	"github.com/isaruh/go-bank-api/repository"
)

type PaymentService struct {
	historyRepo *repository.HistoryRepository
	merchantRepo *repository.MerchantRepository
}

func NewPaymentService(historyRepo *repository.HistoryRepository, merchantRepo *repository.MerchantRepository) *PaymentService {
	return &PaymentService{
		historyRepo: historyRepo,
		merchantRepo: merchantRepo,
	}
}

func (s *PaymentService) CreatePayment(customerID, merchantID string, amount int) (*entity.History, error) {
	_, err := s.merchantRepo.FindByID(merchantID)
	if err != nil {
		s.historyRepo.Create(&entity.History{
			ID: uuid.NewString(),
			CustomerID: customerID,
			Action: "Payment Failed",
			CreatedAt: time.Now(),
		})
		return nil, err
	}

	history := entity.History{
		ID: uuid.NewString(),
		CustomerID: customerID,
		MerchantID: merchantID,
		Action: "Payment",
		Amount: amount,
		CreatedAt: time.Now(),
	}

	fmt.Println("jalan")
	fmt.Println(customerID)

	if err := s.historyRepo.Create(&history); err != nil {
		s.historyRepo.Create(&entity.History{
			ID: uuid.NewString(),
			CustomerID: customerID,
			Action: "Payment Failed",
			CreatedAt: time.Now(),
		})
		return nil, err
	}

	return &history, nil
}