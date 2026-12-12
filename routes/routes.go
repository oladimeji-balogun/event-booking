package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/oladimeji-balogun/event-booking/middlewares"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)

	// grouping the protected routes together and adding the authentication middleware
	authenticate := server.Group("/")
	authenticate.Use(middlewares.Authenticate)
	authenticate.POST("/events", createEvent)
	authenticate.GET("/events/:id", getEventById)
	authenticate.PUT("/events/:id", updateEvent)
	authenticate.DELETE("/events/:id", deleteEvent)

	server.POST("/signup", signup)
	server.POST("/login", login)
	server.GET("/greet", Greet)
}
