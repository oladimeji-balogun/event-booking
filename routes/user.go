package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/oladimeji-balogun/event-booking/models"
	"github.com/oladimeji-balogun/event-booking/utils"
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

func login(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse the request. please use the correct schema."})
		return
	}

	err = user.ValidateCredentials()
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "invalid login credentials."})
		return
	}

	token, err := utils.GenerateToken(user.Email, int64(user.ID))
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not login user."})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "login successful", "token": token})
}
