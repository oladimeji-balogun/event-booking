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

func (e *Event) Save() error {
	// events = append(events, e)
	query := `
		INSERT INTO events(name, description, location, datetime, user_id)
		VALUES (?, ?, ?, ?, ?)
	`

	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()
	result, err := stmt.Exec(e.Name, e.Description, e.Location, e.DateTime, e.UserID)

	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	e.ID = id
	return err
}

func GetAllEvents() ([]Event, error) {
	query := `
		SELECT id, name, description, location, datetime, user_id  FROM events
	`
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	events := make([]Event, 0)
	for rows.Next() {
		var e Event
		err := rows.Scan(&e.ID, &e.Name, &e.Description, &e.Location, &e.DateTime, &e.UserID)
		if err != nil {
			return nil, err
		}
		events = append(events, e)

	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

// function to get event by id
func GetEventById(id int64) (*Event, error) {
	query := `
		SELECT * FROM events
		WHERE id = ?
	`

	row := db.DB.QueryRow(query, id)

	var event Event
	err := row.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &event.DateTime, &event.UserID)

	if err != nil {
		return nil, err
	}

	return &event, nil
}

// a reciever funcion to update an event on the database
func (event *Event) Update() error {
	query := `
		UPDATE events 
		SET name = ?, description = ?, location = ?, datetime = ?
		WHERE id = ?
	`

	// prepare the stmt
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	// inject the data into the stmt
	_, err = stmt.Exec(event.Name, event.Description, event.Location, event.DateTime, event.ID)

	if err != nil {
		return err
	}
	return nil
}

func (event *Event) Delete() error {
	query := `
	DELETE FROM events
	WHERE id = ?
	`

	// prepare the stmt
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	_, err = stmt.Exec(event.ID)
	if err != nil {
		return err
	}

	return nil
}
