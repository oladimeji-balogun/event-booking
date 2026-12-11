package models

import "github.com/oladimeji-balogun/event-booking/db"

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
	_, err = stmt.Exec(user.Email, user.Password)
	if err != nil {
		return err
	}

	return nil
}
