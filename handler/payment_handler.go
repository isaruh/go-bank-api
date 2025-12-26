package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaruh/go-bank-api/model"
	"github.com/isaruh/go-bank-api/service"
)

type PaymentHandler struct {
	paymentService *service.PaymentService
}

func NewPaymentHandler(paymentService *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentService: paymentService}
}

func (h *PaymentHandler) Pay(c *gin.Context) {
	var request model.PaymentRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	customerID := c.GetString("customerID")

	response, err := h.paymentService.CreatePayment(customerID, request.MerchantID, request.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, response)
}