package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// fmt.Print("hello, world!")
	server := gin.Default()
	server.GET("/greet", Greet)
	server.Run(":8080")
}

func Greet(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"message": "hello, world!"})
}
