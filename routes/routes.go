package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/isaruh/go-bank-api/handler"
	"github.com/isaruh/go-bank-api/middleware"
	"github.com/isaruh/go-bank-api/service"
)

func Routes(r *gin.Engine, authService *service.AuthService, authHandler *handler.AuthHandler, paymentHandler *handler.PaymentHandler, historyHandler *handler.HistoryHandler) {
	auth := r.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/register", authHandler.Register)
		auth.POST("/logout", middleware.AuthMiddleware(authService), authHandler.Logout)
	}

	payment := r.Group("/payment")
	payment.Use(middleware.AuthMiddleware(authService))
	{
		payment.POST("", paymentHandler.Pay)
	}

	history := r.Group("/history")
	history.Use(middleware.AuthMiddleware(authService))
	{
		history.GET("/my-histories", historyHandler.GetMyHistories)
	}
}