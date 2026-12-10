package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/oladimeji-balogun/event-booking/db"
	"github.com/oladimeji-balogun/event-booking/models"
)

func main() {

	// fmt.Print("hello, world!")

	db.InitDB()
	server := gin.Default()
	server.GET("/greet", Greet)
	server.GET("/events", getEvents)
	server.POST("/events", createEvent)
	server.Run(":8080")
}

func Greet(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"message": "hello, world!"})
}

func getEvents(context *gin.Context) {
	var events = models.GetAllEvents()
	context.JSON(200, events)
}

func createEvent(context *gin.Context) {
	var event models.Event
	context.ShouldBindJSON(&event)
	event.ID = 1
	event.UserID = 1

	event.Save()
	context.JSON(
		http.StatusCreated,
		gin.H{
			"message": "event created successfully.",
			"event":   event,
		},
	)

}
