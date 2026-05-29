package middleware

import (
	"net/http"

	"github.com/gauravjain98/magicStreamLearning/server/magicstreamserver/utils"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := utils.GetAccessToken(c)

		if err != nil {
			utils.ReturnAndLogError(c, http.StatusUnauthorized, err.Error(), nil)
			c.Abort()
			return
		}

		claims, err := utils.ValidateToken(token)

		if err != nil {
			utils.ReturnAndLogError(c, http.StatusUnauthorized, "Invalid token", err)
			c.Abort()
			return
		}

		// We can get this from the c in the controller
		c.Set("userId", claims.UserId)
		c.Set("role", claims.Role)

		// Opposite of abort
		c.Next()
	}
}
