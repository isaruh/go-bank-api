package repository

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/isaruh/go-bank-api/entity"
)

type MerchantRepository struct {
	dataPath string
}

func NewMerchantRepository(dataPath string) *MerchantRepository {
	return &MerchantRepository{dataPath: dataPath}
}

func (r *MerchantRepository) FindAll() ([]entity.Merchant, error) {
	file, err := os.ReadFile(r.dataPath)
	if err != nil {
		return nil, err
	}

	var merchants []entity.Merchant
	if err := json.Unmarshal(file, &merchants); err != nil {
		return nil, err
	}

	return merchants, nil
}

func (r *MerchantRepository) FindByID(id string) (*entity.Merchant, error) {
	merchants, err := r.FindAll()
	if err != nil {
		return nil, err
	}

	for _, m := range merchants {
		if m.ID == id {
			return &m, nil
		}
	}

	return nil, errors.New("merchant not found")
}