package service

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/isaruh/go-bank-api/entity"
	"github.com/isaruh/go-bank-api/model"
	"github.com/isaruh/go-bank-api/repository"
	"github.com/isaruh/go-bank-api/utils"
)

type AuthService struct {
	customerRepo *repository.CustomerRepository
	historyRepo  *repository.HistoryRepository
	sessions     map[string]string
}

func NewAuthService(
	customerRepo *repository.CustomerRepository,
	historyRepo *repository.HistoryRepository,
) *AuthService {
	return &AuthService{
		customerRepo: customerRepo,
		historyRepo:  historyRepo,
		sessions:     make(map[string]string),
	}
}

func (s *AuthService) LoginCustomer(email, password string) (*model.LoginResponse, error) {
	customer, err := s.customerRepo.FindByEmail(email)
	if err != nil {
		s.historyRepo.Create(&entity.History{
			ID:        uuid.NewString(),
			Action:    "Login Failed",
			CreatedAt: time.Now(),
		})
		return nil, errors.New("invalid email or password")
	}

	if !utils.CheckPassword(password, customer.Password) {
		s.historyRepo.Create(&entity.History{
			ID:        uuid.NewString(),
			Action:    "Login Failed",
			CreatedAt: time.Now(),
		})
		return nil, errors.New("invalid email or password")
	}

	token := uuid.NewString()
	s.sessions[token] = customer.ID

	s.historyRepo.Create(&entity.History{
		ID:         uuid.NewString(),
		CustomerID: customer.ID,
		Action:     "Login Success",
		CreatedAt:  time.Now(),
	})

	response := model.LoginResponse{
		Token: token,
		Name:  customer.Name,
		Email: customer.Email,
	}

	return &response, nil
}

func (s *AuthService) LogoutCustomer(token string) error {
	customerID, exists := s.sessions[token]
	if !exists {
		return errors.New("invalid token")
	}

	delete(s.sessions, token)

	s.historyRepo.Create(&entity.History{
		ID:         uuid.NewString(),
		CustomerID: customerID,
		Action:     "Logout",
		CreatedAt:  time.Now(),
	})

	return nil
}

func (s *AuthService) RegisterCustomer(name, email, password string) (*model.CustomerResponse, error) {
	if _, err := s.customerRepo.FindByEmail(email); err == nil {
		s.historyRepo.Create(&entity.History{
			ID:        uuid.NewString(),
			Action:    "Register Failed",
			CreatedAt: time.Now(),
		})
		return nil, errors.New("email already exist")
	}

	hashedPass, err := utils.HashPassword(password)
	if err != nil {
		s.historyRepo.Create(&entity.History{
			ID:        uuid.NewString(),
			Action:    "Register Failed",
			CreatedAt: time.Now(),
		})
		return nil, err
	}

	customer := entity.Customer{
		ID:       uuid.NewString(),
		Name:     name,
		Email:    email,
		Password: hashedPass,
	}

	if err := s.customerRepo.Create(&customer); err != nil {
		s.historyRepo.Create(&entity.History{
			ID:        uuid.NewString(),
			Action:    "Register Failed",
			CreatedAt: time.Now(),
		})
		return nil, errors.New("register failed")
	}

	s.historyRepo.Create(&entity.History{
		ID:         uuid.NewString(),
		CustomerID: customer.ID,
		Action:     "Register Success",
		CreatedAt:  time.Now(),
	})

	response := model.CustomerResponse{
		ID:    customer.ID,
		Name:  customer.Name,
		Email: customer.Email,
	}

	return &response, nil
}

func (s *AuthService) GetCustomerIDByToken(token string) (string, error) {
	customerID, exists := s.sessions[token]
	if !exists {
		return "", errors.New("unauthorized")
	}

	return customerID, nil
}
