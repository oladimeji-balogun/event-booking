package routes

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/oladimeji-balogun/event-booking/models"
)

func registerForEvent(context *gin.Context) {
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

	// so we can construct a registration now
	var registration models.Registration
	registration.EventID = event.ID
	registration.UserID = userId

	// save registration in database
	err = registration.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "registration failed."})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "registration successful."})
}

func cancelRegistrationForEvent(context *gin.Context) {
	userId := context.GetInt64("userId")
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "unable to parse the id."})
		return
	}
	registration, err := models.GetRegistrationById(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			context.JSON(http.StatusNotFound, gin.H{"message": "registration not found!"})
			return
		}
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not get the registration from the database."})
		return
	}

	// check if the user is authorised to delete the event.
	if userId != registration.UserID {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "you're not authorized to cancel this registrations"})
		return
	}

	err = registration.Delete()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "failed to cancel registration"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "successfully cancelled registration."})

}
