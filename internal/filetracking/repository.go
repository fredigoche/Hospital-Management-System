package filetracking

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type FileMovement struct {
	ID           int     `json:"id"`
	PatientID    int     `json:"patient_id"`
	FromLocation string  `json:"from_location"`
	ToLocation   string  `json:"to_location"`
	Status       string  `json:"status"`
	SentAt       string  `json:"sent_at"`
	ReceivedAt   *string `json:"received_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) CreateMovement(ctx context.Context, movement FileMovement) (FileMovement, error) {
	err := r.db.QueryRow(
		ctx,
		`INSERT INTO file_movements
			(patient_id, from_location, to_location)
		 VALUES ($1, $2, $3)
		 RETURNING id, patient_id, from_location, to_location,
		           status, sent_at::text, received_at::text`,
		movement.PatientID,
		movement.FromLocation,
		movement.ToLocation,
	).Scan(
		&movement.ID,
		&movement.PatientID,
		&movement.FromLocation,
		&movement.ToLocation,
		&movement.Status,
		&movement.SentAt,
		&movement.ReceivedAt,
	)

	if err != nil {
		return FileMovement{}, err
	}

	return movement, nil
}

func (r *Repository) ReceiveMovement(ctx context.Context, id int) (FileMovement, error) {
	var movement FileMovement

	err := r.db.QueryRow(
		ctx,
		`UPDATE file_movements
		 SET status = 'received',
		     received_at = CURRENT_TIMESTAMP
		 WHERE id = $1
		 RETURNING id, patient_id, from_location, to_location,
		           status, sent_at::text, received_at::text`,
		id,
	).Scan(
		&movement.ID,
		&movement.PatientID,
		&movement.FromLocation,
		&movement.ToLocation,
		&movement.Status,
		&movement.SentAt,
		&movement.ReceivedAt,
	)

	if err != nil {
		return FileMovement{}, err
	}

	return movement, nil
}

func (r *Repository) GetMovementsByPatientID(ctx context.Context, patientID int) ([]FileMovement, error) {
	rows, err := r.db.Query(
		ctx,
		`SELECT id, patient_id, from_location, to_location,
		        status, sent_at::text, received_at::text
		 FROM file_movements
		 WHERE patient_id = $1
		 ORDER BY sent_at ASC`,
		patientID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movements []FileMovement

	for rows.Next() {
		var movement FileMovement

		err := rows.Scan(
			&movement.ID,
			&movement.PatientID,
			&movement.FromLocation,
			&movement.ToLocation,
			&movement.Status,
			&movement.SentAt,
			&movement.ReceivedAt,
		)
		if err != nil {
			return nil, err
		}

		movements = append(movements, movement)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return movements, nil
}
func (r *Repository) GetCurrentLocation(ctx context.Context, patientID int) (string, error) {
	var location string

	err := r.db.QueryRow(
		ctx,
		`SELECT to_location
		 FROM file_movements
		 WHERE patient_id = $1
		 ORDER BY sent_at DESC
		 LIMIT 1`,
		patientID,
	).Scan(&location)

	if err != nil {
		return "", err
	}

	return location, nil
}
