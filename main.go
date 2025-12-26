package main

import (
	"github.com/gin-gonic/gin"
	"github.com/isaruh/go-bank-api/handler"
	"github.com/isaruh/go-bank-api/repository"
	"github.com/isaruh/go-bank-api/routes"
	"github.com/isaruh/go-bank-api/service"
)

func main() {
	r := gin.Default()

	// repository
	customerRepo := repository.NewCustomerRepository("data/customers.json")
	merchantRepo := repository.NewMerchantRepository("data/merchants.json")
	historyRepo := repository.NewHistoryRepository("data/histories.json")

	// service
	authService := service.NewAuthService(customerRepo, historyRepo)
	paymentService := service.NewPaymentService(historyRepo, merchantRepo)
	historyService := service.NewHistoryService(historyRepo)

	// handler
	authHandler := handler.NewAuthHandler(authService)
	paymentHandler := handler.NewPaymentHandler(paymentService)
	historyHandler := handler.NewHistoryHandler(historyService)

	// routes
	routes.Routes(r, authService, authHandler, paymentHandler, historyHandler)

	r.Run(":8080")
}