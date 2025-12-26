package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaruh/go-bank-api/service"
)

type HistoryHandler struct {
	historyService *service.HistoryService
}

func NewHistoryHandler(historyService *service.HistoryService) *HistoryHandler {
	return &HistoryHandler{historyService: historyService}
}

func (h *HistoryHandler) GetMyHistories(c *gin.Context) {
	customerID := c.GetString("customerID")

	response, err := h.historyService.GetMyHistories(customerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}