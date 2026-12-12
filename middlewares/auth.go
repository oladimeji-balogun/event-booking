package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/oladimeji-balogun/event-booking/utils"
)

func Authenticate(context *gin.Context) {
	token := context.GetHeader("Authorization")
	if token == "" {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "unathorized"})
		return
	}

	userId, err := utils.VerifyToken(token)
	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "unathorized."})
		return
	}
	context.Set("userId", userId)
	context.Next()
}
