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
	events, err := models.GetAllEvents()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch events!"})
	}
	context.JSON(200, gin.H{"events": events})
}

func createEvent(context *gin.Context) {
	var event models.Event
	context.ShouldBindJSON(&event)

	event.UserID = 1

	err := event.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "event creation failed!"})
	}
	context.JSON(
		http.StatusCreated,
		gin.H{
			"message": "event created successfully.",
			"event":   event,
		},
	)

}
