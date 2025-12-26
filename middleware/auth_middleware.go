package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/isaruh/go-bank-api/service"
)

func AuthMiddleware(authService *service.AuthService) gin.HandlerFunc {
	return func (c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		
		if authHeader == "" {
			c.AbortWithStatusJSON(401, gin.H{
				"error": "missing token",
			})
			return 
		}

		k := strings.Split(authHeader, " ")
		if len(k) != 2 || k[0] != "Bearer" {
			c.AbortWithStatusJSON(401, gin.H{
				"error": "invalid token format",
			})
			return
		}

		token := k[1]

		customerID, err := authService.GetCustomerIDByToken(token)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{
				"error": "unauthorization",
			})
			return 
		}

		c.Set("customerID", customerID)
		c.Set("token", token)
		c.Next()
	}
}