package service

import (
	"github.com/isaruh/go-bank-api/entity"
	"github.com/isaruh/go-bank-api/repository"
)

type HistoryService struct {
	historyRepo *repository.HistoryRepository
}

func NewHistoryService(historyRepo *repository.HistoryRepository) *HistoryService {
	return &HistoryService{historyRepo: historyRepo}
}

func (s *HistoryService) GetMyHistories(id string) ([]entity.History, error) {
	histories, err := s.historyRepo.FindByCustomerID(id)
	if err != nil {
		return nil, err
	}

	return histories, nil
}