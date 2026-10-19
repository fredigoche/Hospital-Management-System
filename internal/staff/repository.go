package staff

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrDuplicateEmail = errors.New("a staff member with this email already exists")

func isDuplicateEmailError(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "staff_email_unique_lower"
}

type Staff struct {
	ID          int    `json:"id"`
	StaffNumber string `json:"staff_number"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Role        string `json:"role"`
	Department  string `json:"department"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateStaff(ctx context.Context, person Staff) (Staff, error) {
	err := r.db.QueryRow(
		ctx,
		`INSERT INTO staff
			(first_name, last_name, role, department, phone, email)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, staff_number, first_name, last_name,
		           role, department, phone, email`,
		person.FirstName,
		person.LastName,
		person.Role,
		person.Department,
		person.Phone,
		person.Email,
	).Scan(
		&person.ID,
		&person.StaffNumber,
		&person.FirstName,
		&person.LastName,
		&person.Role,
		&person.Department,
		&person.Phone,
		&person.Email,
	)

	if err != nil {
		if isDuplicateEmailError(err) {
			return Staff{}, ErrDuplicateEmail

		}

		return Staff{}, err

	}

	return person, nil
}

func (r *Repository) GetStaff(ctx context.Context) ([]Staff, error) {
	rows, err := r.db.Query(
		ctx,
		`SELECT id, staff_number, first_name, last_name,
		        role, department, phone, email
		 FROM staff
		 ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var staffMembers []Staff

	for rows.Next() {
		var person Staff

		err := rows.Scan(
			&person.ID,
			&person.StaffNumber,
			&person.FirstName,
			&person.LastName,
			&person.Role,
			&person.Department,
			&person.Phone,
			&person.Email,
		)
		if err != nil {
			return nil, err
		}

		staffMembers = append(staffMembers, person)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return staffMembers, nil
}
func (r *Repository) GetStaffByID(ctx context.Context, id int) (Staff, error) {
	var person Staff

	err := r.db.QueryRow(
		ctx,
		`SELECT id, staff_number, first_name, last_name,
		        role, department, phone, email
		 FROM staff
		 WHERE id = $1`,
		id,
	).Scan(
		&person.ID,
		&person.StaffNumber,
		&person.FirstName,
		&person.LastName,
		&person.Role,
		&person.Department,
		&person.Phone,
		&person.Email,
	)

	if err != nil {
		return Staff{}, err
	}

	return person, nil
}
func (r *Repository) UpdateStaff(ctx context.Context, id int, person Staff) (Staff, error) {
	err := r.db.QueryRow(
		ctx,
		`UPDATE staff
		 SET first_name = $1,
		     last_name = $2,
		     role = $3,
		     department = $4,
		     phone = $5,
		     email = $6,
		     updated_at = CURRENT_TIMESTAMP
		 WHERE id = $7
		 RETURNING id, staff_number, first_name, last_name,
		           role, department, phone, email`,
		person.FirstName,
		person.LastName,
		person.Role,
		person.Department,
		person.Phone,
		person.Email,
		id,
	).Scan(
		&person.ID,
		&person.StaffNumber,
		&person.FirstName,
		&person.LastName,
		&person.Role,
		&person.Department,
		&person.Phone,
		&person.Email,
	)

	if err != nil {
		if isDuplicateEmailError(err) {
			return Staff{}, ErrDuplicateEmail
		}

		return Staff{}, err
	}

	return person, nil
}
func (r *Repository) SearchStaff(ctx context.Context, query string) ([]Staff, error) {
	rows, err := r.db.Query(
		ctx,
		`SELECT id, staff_number, first_name, last_name,
		        role, department, phone, email
		 FROM staff
		 WHERE staff_number ILIKE $1
		    OR first_name ILIKE $1
		    OR last_name ILIKE $1
		    OR department ILIKE $1
		 ORDER BY id
		 LIMIT 50`,
		"%"+query+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var staffMembers []Staff

	for rows.Next() {
		var person Staff

		err := rows.Scan(
			&person.ID,
			&person.StaffNumber,
			&person.FirstName,
			&person.LastName,
			&person.Role,
			&person.Department,
			&person.Phone,
			&person.Email,
		)
		if err != nil {
			return nil, err
		}

		staffMembers = append(staffMembers, person)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return staffMembers, nil
}
