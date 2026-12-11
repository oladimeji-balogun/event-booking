package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Greet(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"message": "hello, world!"})
}
