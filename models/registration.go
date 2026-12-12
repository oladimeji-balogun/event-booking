package models

import "github.com/oladimeji-balogun/event-booking/db"

type Registration struct {
	ID      int64 `json:"id"`
	EventID int64 `json:"event_id"`
	UserID  int64 `json:"user_id"`
}

func (r *Registration) Save() error {
	query := `
		INSERT INTO registrations(event_id, user_id)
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

func GetRegistrationById(id int64) (*Registration, error) {
	query := `
		SELECT * FROM registrations
		WHERE id = ?
	`

	row := db.DB.QueryRow(query, id)

	var registration Registration
	err := row.Scan(&registration.ID, &registration.EventID, &registration.UserID)
	if err != nil {
		return nil, err
	}

	return &registration, nil

}
