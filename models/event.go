package models

import (
	"time"

	"github.com/oladimeji-balogun/event-booking/db"
)

type Event struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name" binding:"required"`
	Location    string    `json:"location" binding:"required"`
	Description string    `json:"description" binding:"required"`
	DateTime    time.Time `json:"datetime"`
	UserID      int       `json:"user_id"`
}

var events = []Event{}

func (e Event) Save() error {
	// events = append(events, e)
	query := `
		INSERT INTO TABLE events(id, name, description, location, datetime, user_id)
		VALUES (?, ?, ?, ?, ?)
	`

	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()
	result, err := stmt.Exec(e.ID, e.Name, e.Description, e.Location, e.DateTime, e.UserID)

	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	e.ID = id
	return err
}

func GetAllEvents() []Event {
	return events
}
