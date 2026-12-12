package models

import (
	"database/sql"
	"errors"

	"github.com/oladimeji-balogun/event-booking/db"
	"github.com/oladimeji-balogun/event-booking/utils"
)

type User struct {
	ID       int
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// function to save user to datebase
func (user *User) Save() error {
	query := `
	INSERT INTO users (email, password)
	VALUES (?, ?)
	`
	// prepare the stmt
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return err
	}
	_, err = stmt.Exec(user.Email, hashedPassword)
	if err != nil {
		return err
	}

	return nil
}

func (user *User) ValidateCredentials() error {
	query := "SELECT id, password FROM users WHERE email = ?"
	// query the database
	row := db.DB.QueryRow(query, user.Email)

	var savedPassword string
	err := row.Scan(&user.ID, &savedPassword)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("invalid credentials")
		}
		return err

	}

	// now check whether password match with the provided one
	passwordMatch := utils.CheckPasswordMatch(user.Password, savedPassword)
	if !passwordMatch {
		return errors.New("invalid credentials")
	}

	return nil
}
