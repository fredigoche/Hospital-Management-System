package filetracking

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrMovementNotFound          = errors.New("file movement not found")
	ErrMovementAlreadyReceived   = errors.New("file movement has already been received")
	ErrMovementCannotBeCancelled = errors.New("file movement cannot be cancelled")
)

type FileMovement struct {
	ID                 int     `json:"id"`
	PatientID          int     `json:"patient_id"`
	FromLocation       string  `json:"from_location"`
	ToLocation         string  `json:"to_location"`
	Status             string  `json:"status"`
	SentAt             string  `json:"sent_at"`
	ReceivedAt         *string `json:"received_at"`
	SentBy             *string `json:"sent_by"`
	ReceivedBy         *string `json:"received_by"`
	CancelledAt        *string `json:"cancelled_at"`
	CancelledBy        *string `json:"cancelled_by"`
	CancellationReason *string `json:"cancellation_reason"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) CreateMovement(
	ctx context.Context,
	movement FileMovement,
) (FileMovement, error) {
	err := r.db.QueryRow(
		ctx,
		`INSERT INTO file_movements
			(patient_id, from_location, to_location, sent_by)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, patient_id, from_location, to_location,
		           status, sent_at::text, received_at::text,
		           sent_by, received_by, cancelled_at::text,
		           cancelled_by, cancellation_reason`,
		movement.PatientID,
		movement.FromLocation,
		movement.ToLocation,
		movement.SentBy,
	).Scan(
		&movement.ID,
		&movement.PatientID,
		&movement.FromLocation,
		&movement.ToLocation,
		&movement.Status,
		&movement.SentAt,
		&movement.ReceivedAt,
		&movement.SentBy,
		&movement.ReceivedBy,
		&movement.CancelledAt,
		&movement.CancelledBy,
		&movement.CancellationReason,
	)

	if err != nil {
		return FileMovement{}, err
	}

	return movement, nil
}

func (r *Repository) ReceiveMovement(
	ctx context.Context,
	id int,
	receivedBy string,
) (FileMovement, error) {
	var movement FileMovement

	err := r.db.QueryRow(
		ctx,
		`UPDATE file_movements
		 SET status = 'received',
		     received_at = CURRENT_TIMESTAMP,
		     received_by = $1
		 WHERE id = $2
		   AND status = 'in_transit'
		 RETURNING id, patient_id, from_location, to_location,
		           status, sent_at::text, received_at::text,
		           sent_by, received_by`,
		receivedBy,
		id,
	).Scan(
		&movement.ID,
		&movement.PatientID,
		&movement.FromLocation,
		&movement.ToLocation,
		&movement.Status,
		&movement.SentAt,
		&movement.ReceivedAt,
		&movement.SentBy,
		&movement.ReceivedBy,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		var status string

		checkErr := r.db.QueryRow(
			ctx,
			`SELECT status
			 FROM file_movements
			 WHERE id = $1`,
			id,
		).Scan(&status)

		if errors.Is(checkErr, pgx.ErrNoRows) {
			return FileMovement{}, ErrMovementNotFound
		}

		if checkErr != nil {
			return FileMovement{}, checkErr
		}

		if status == "received" {
			return FileMovement{}, ErrMovementAlreadyReceived
		}

		return FileMovement{}, errors.New(
			"file movement could not be received",
		)
	}

	if err != nil {
		return FileMovement{}, err
	}

	return movement, nil
}

func (r *Repository) GetMovementsByPatientID(
	ctx context.Context,
	patientID int,
) ([]FileMovement, error) {

	rows, err := r.db.Query(
		ctx,
		`SELECT id, patient_id, from_location, to_location,
		        status, sent_at::text, received_at::text,
		        sent_by, received_by, cancelled_at::text,
		        cancelled_by, cancellation_reason
		 FROM file_movements
		 WHERE patient_id = $1
		 ORDER BY sent_at DESC, id DESC`,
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
			&movement.SentBy,
			&movement.ReceivedBy,
			&movement.CancelledAt,
			&movement.CancelledBy,
			&movement.CancellationReason,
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

func (r *Repository) GetCurrentLocation(
	ctx context.Context,
	patientID int,
) (string, error) {
	var location string

	err := r.db.QueryRow(
		ctx,
		`SELECT
		        CASE
		            WHEN status = 'in_transit' THEN from_location
		            WHEN status = 'received' THEN to_location
                            WHEN status = 'cancelled' THEN from_location
		        END
		 FROM file_movements
		 WHERE patient_id = $1
		 ORDER BY sent_at DESC, id DESC
		 LIMIT 1`,
		patientID,
	).Scan(&location)

	if err != nil {
		return "", err
	}

	return location, nil
}
func (r *Repository) CancelMovement(ctx context.Context, id int, cancelledBy string, reason string) (FileMovement, error) {
	var movement FileMovement

	err := r.db.QueryRow(
		ctx,
		`UPDATE file_movements
         SET status = 'cancelled',
             cancelled_at = CURRENT_TIMESTAMP,
             cancelled_by = $1,
             cancellation_reason = $2
         WHERE id = $3
           AND status = 'in_transit'
         RETURNING id, patient_id, from_location, to_location,
                   status, sent_at::text, received_at::text,
                   sent_by, received_by, cancelled_at::text,
                   cancelled_by, cancellation_reason`,
		cancelledBy,
		reason,
		id,
	).Scan(
		&movement.ID,
		&movement.PatientID,
		&movement.FromLocation,
		&movement.ToLocation,
		&movement.Status,
		&movement.SentAt,
		&movement.ReceivedAt,
		&movement.SentBy,
		&movement.ReceivedBy,
		&movement.CancelledAt,
		&movement.CancelledBy,
		&movement.CancellationReason,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		var status string

		checkErr := r.db.QueryRow(
			ctx,
			`SELECT status FROM file_movements WHERE id = $1`,
			id,
		).Scan(&status)

		if errors.Is(checkErr, pgx.ErrNoRows) {
			return FileMovement{}, ErrMovementNotFound
		}

		if checkErr != nil {
			return FileMovement{}, checkErr
		}

		return FileMovement{}, ErrMovementCannotBeCancelled
	}

	if err != nil {
		return FileMovement{}, err
	}

	return movement, nil
}
