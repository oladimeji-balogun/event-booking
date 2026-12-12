package routes

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/oladimeji-balogun/event-booking/models"
)

func getEvents(context *gin.Context) {
	events, err := models.GetAllEvents()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch events!"})
	}
	context.JSON(200, gin.H{"events": events})
}

func createEvent(context *gin.Context) {
	// protecting the create event route
	userId := context.GetInt64("userId")
	var event models.Event
	context.ShouldBindJSON(&event)

	event.UserID = userId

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

func getEventById(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse the provided event id."})
		return
	}

	event, err := models.GetEventById(id)
	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			context.JSON(http.StatusNotFound, gin.H{"message": "event with id not found."})
			return
		}
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch the event."})
		return
	}

	context.JSON(http.StatusOK, gin.H{"event": event})

}

// function to update event
func updateEvent(context *gin.Context) {
	userId := context.GetInt64("userId")
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "unable to parse the id."})
		return
	}
	event, err := models.GetEventById(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			context.JSON(http.StatusNotFound, gin.H{"message": "event not found!"})
			return
		}
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not get the event from the database."})
		return
	}
	// check whther the authenticated user is authorised to update the event
	if event.UserID != userId {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "you're not authorised to update this event."})
		return
	}

	var updatedEvent models.Event
	err = context.ShouldBindJSON(&updatedEvent)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
	}
	updatedEvent.ID = id
	err = updatedEvent.Update()
	if err != nil {

		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not update event."})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "event updated successfuly."})

}

func deleteEvent(context *gin.Context) {
	userId := context.GetInt64("userId")
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "unable to parse the id."})
		return
	}
	event, err := models.GetEventById(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			context.JSON(http.StatusNotFound, gin.H{"message": "event not found!"})
			return
		}
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not get the event from the database."})
		return
	}
	// check whther the authenticated user is authorised to update the event
	if event.UserID != userId {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "you're not authorised to delete this event."})
		return
	}

	err = event.Delete()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "deletion operation failed."})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "event deleted successfully"})

}
