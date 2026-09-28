package patients

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Patient struct {
	ID            int    `json:"id"`
	PatientNumber string `json:"patient_number"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	DateOfBirth   string `json:"date_of_birth"`
	Gender        string `json:"gender"`
	Phone         string `json:"phone"`
	Address       string `json:"address"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) CreatePatient(ctx context.Context, patient Patient) (Patient, error) {
	err := r.db.QueryRow(
		ctx,
		`INSERT INTO patients
			(first_name, last_name, date_of_birth, gender, phone, address)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, patient_number, first_name, last_name,
		           date_of_birth::text, gender, phone, address`,
		patient.FirstName,
		patient.LastName,
		patient.DateOfBirth,
		patient.Gender,
		patient.Phone,
		patient.Address,
	).Scan(
		&patient.ID,
		&patient.PatientNumber,
		&patient.FirstName,
		&patient.LastName,
		&patient.DateOfBirth,
		&patient.Gender,
		&patient.Phone,
		&patient.Address,
	)

	if err != nil {
		return Patient{}, err
	}

	return patient, nil
}

func (r *Repository) GetPatients(ctx context.Context) ([]Patient, error) {
	rows, err := r.db.Query(
		ctx,
		`SELECT id, patient_number, first_name, last_name,
		        date_of_birth::text, gender, phone, address
		 FROM patients
		 ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patients []Patient

	for rows.Next() {
		var patient Patient

		err := rows.Scan(
			&patient.ID,
			&patient.PatientNumber,
			&patient.FirstName,
			&patient.LastName,
			&patient.DateOfBirth,
			&patient.Gender,
			&patient.Phone,
			&patient.Address,
		)
		if err != nil {
			return nil, err
		}

		patients = append(patients, patient)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return patients, nil
}

func (r *Repository) GetPatientByID(ctx context.Context, id int) (Patient, error) {
	var patient Patient

	err := r.db.QueryRow(
		ctx,
		`SELECT id, patient_number, first_name, last_name,
		        date_of_birth::text, gender, phone, address
		 FROM patients
		 WHERE id = $1`,
		id,
	).Scan(
		&patient.ID,
		&patient.PatientNumber,
		&patient.FirstName,
		&patient.LastName,
		&patient.DateOfBirth,
		&patient.Gender,
		&patient.Phone,
		&patient.Address,
	)

	if err != nil {
		return Patient{}, err
	}

	return patient, nil
}

func (r *Repository) SearchPatients(ctx context.Context, query string) ([]Patient, error) {
	rows, err := r.db.Query(
		ctx,
		`SELECT id, patient_number, first_name, last_name,
		        date_of_birth::text, gender, phone, address
		 FROM patients
		 WHERE patient_number ILIKE $1
		    OR first_name ILIKE $1
		    OR last_name ILIKE $1
		    OR phone ILIKE $1
		 ORDER BY id`,
		"%"+query+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patients []Patient

	for rows.Next() {
		var patient Patient

		err := rows.Scan(
			&patient.ID,
			&patient.PatientNumber,
			&patient.FirstName,
			&patient.LastName,
			&patient.DateOfBirth,
			&patient.Gender,
			&patient.Phone,
			&patient.Address,
		)
		if err != nil {
			return nil, err
		}

		patients = append(patients, patient)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return patients, nil
}

func (r *Repository) UpdatePatient(ctx context.Context, id int, patient Patient) (Patient, error) {
	err := r.db.QueryRow(
		ctx,
		`UPDATE patients
		 SET first_name = $1,
		     last_name = $2,
		     date_of_birth = $3,
		     gender = $4,
		     phone = $5,
		     address = $6,
		     updated_at = CURRENT_TIMESTAMP
		 WHERE id = $7
		 RETURNING id, patient_number, first_name, last_name,
		           date_of_birth::text, gender, phone, address`,
		patient.FirstName,
		patient.LastName,
		patient.DateOfBirth,
		patient.Gender,
		patient.Phone,
		patient.Address,
		id,
	).Scan(
		&patient.ID,
		&patient.PatientNumber,
		&patient.FirstName,
		&patient.LastName,
		&patient.DateOfBirth,
		&patient.Gender,
		&patient.Phone,
		&patient.Address,
	)

	if err != nil {
		return Patient{}, err
	}

	return patient, nil
}
