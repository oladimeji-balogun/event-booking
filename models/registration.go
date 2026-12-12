package models

import "github.com/oladimeji-balogun/event-booking/db"

type Registration struct {
	ID      int64 `json:"id"`
	EventID int64 `json:"event_id"`
	UserID  int64 `json:"user_id"`
}

func (r *Registration) Save() error {
	query := `
		INSERT INTO registrations
		VALUES (?, ?)
	`
	// prepare stmt
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()
	_, err = stmt.Exec(r.EventID, r.UserID)
	if err != nil {
		return err
	}
	return nil
}

func (r *Registration) Delete() error {
	query := `
		DELETE FROM registrations
		WHERE id = ?
	`
	// prepare stmt
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()
	_, err = stmt.Exec(r.ID)
	if err != nil {
		return err
	}
	return nil

}
