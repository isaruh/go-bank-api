package repository

import (
	"encoding/json"
	"os"

	"github.com/isaruh/go-bank-api/entity"
)

type HistoryRepository struct {
	dataPath string
}

func NewHistoryRepository(dataPath string) *HistoryRepository {
	return &HistoryRepository{dataPath: dataPath}
}

func (r *HistoryRepository) FindAll() ([]entity.History, error) {
	file, err := os.ReadFile(r.dataPath)
	if err != nil {
		return nil, err
	}

	var histories []entity.History
	if err := json.Unmarshal(file, &histories); err != nil {
		return nil, err
	}

	return histories, nil
}

func (r *HistoryRepository) FindByCustomerID(id string) ([]entity.History, error) {
	allHistories, err := r.FindAll()
	if err != nil {
		return nil, err
	}

	var histories []entity.History
	for _, h := range allHistories {
		if h.CustomerID == id {
			histories = append(histories, h)
		}
	}

	return histories, nil
}

func (r *HistoryRepository) Create(history *entity.History) error {
	histories, err := r.FindAll()
	if err != nil {
		return err
	}

	histories = append(histories, *history)
	jsonData, err := json.MarshalIndent(histories, "", "\t")
	if err != nil {
		return err
	}

	return os.WriteFile(r.dataPath, jsonData, 0644)
}