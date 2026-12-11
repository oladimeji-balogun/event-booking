package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/oladimeji-balogun/event-booking/models"
)

func signup(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse the data in the request body. please use the correct schema."})
		return
	}

	// save the user to the database
	err = user.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "signup failed! please try again."})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "signup succesfull."})
}
