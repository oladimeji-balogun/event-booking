package main

import (
	"github.com/gin-gonic/gin"
	"github.com/oladimeji-balogun/event-booking/db"
	"github.com/oladimeji-balogun/event-booking/routes"
)

func main() {

	// fmt.Print("hello, world!")

	db.InitDB()
	server := gin.Default()
	routes.RegisterRoutes(server)
	server.Run(":8080")
}
