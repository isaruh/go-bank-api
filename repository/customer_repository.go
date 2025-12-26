package repository

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/isaruh/go-bank-api/entity"
)

type CustomerRepository struct {
	dataPath string
}

func NewCustomerRepository(dataPath string) *CustomerRepository {
	return &CustomerRepository{dataPath: dataPath}
}

func (r *CustomerRepository) FindAll() ([]entity.Customer, error) {
	file, err := os.ReadFile(r.dataPath)
	if err != nil {
		return nil, err
	}

	var customers []entity.Customer
	if err := json.Unmarshal(file, &customers); err != nil {
		return nil, err
	}

	return customers, nil
}

func (r *CustomerRepository) FindByEmail(email string) (*entity.Customer, error) {
	customer, err := r.FindAll()
	if err != nil {
		return nil, err
	}

	for _, c := range customer {
		if c.Email == email {
			return &c, nil
		}
	}

	return nil, errors.New("customer not found")
}

func (r *CustomerRepository) Create(customer *entity.Customer) error {
	customers, err := r.FindAll()
	if err != nil {
		return err
	}

	customers = append(customers, *customer)
	jsonData, err := json.MarshalIndent(customers, "", "\t")
	if err != nil {
		return err
	}

	return os.WriteFile(r.dataPath, jsonData, 0644)
}