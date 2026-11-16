package filetracking

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCreateMovementIntegration(t *testing.T) {

	databaseURL := os.Getenv("TEST_DATABASE_URL")

	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatalf("Failed to parse database URL: %v", err)
	}

	if config.ConnConfig.Database != "hospital_test_db" {
		t.Fatal("Integration tests must use hospital_test_db")
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("Failed to ping database: %v", err)
	}

	var patientID int

	err = pool.QueryRow(
		ctx,
		`INSERT INTO patients (first_name, last_name)
		 VALUES ($1, $2)
		 RETURNING id`,
		"Integration",
		"TestPatient",
	).Scan(&patientID)

	if err != nil {
		t.Fatalf("Failed to create test patient: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cleanupCancel()

		_, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM file_movements WHERE patient_id = $1`,
			patientID,
		)
		if err != nil {
			t.Errorf("Failed to clean up movements: %v", err)
		}

		_, err = pool.Exec(
			cleanupCtx,
			`DELETE FROM patients WHERE id = $1`,
			patientID,
		)
		if err != nil {
			t.Errorf("Failed to clean up patient: %v", err)
		}
	})

	repository := NewRepository(pool)

	movement := FileMovement{
		PatientID:    patientID,
		FromLocation: "Reception",
		ToLocation:   "Records Department",
		SentBy:       stringPointer("Reception"),
	}

	createdMovement, err := repository.CreateMovement(ctx, movement)
	if err != nil {
		t.Fatalf("Failed to create movement: %v", err)
	}

	if createdMovement.ID <= 0 {
		t.Error("Expected movement ID to be greater than zero")
	}

	if createdMovement.PatientID != patientID {
		t.Errorf(
			"Expected patient ID %d, got %d",
			patientID,
			createdMovement.PatientID,
		)
	}

	if createdMovement.Status != "in_transit" {
		t.Errorf(
			"Expected status in_transit, got %s",
			createdMovement.Status,
		)
	}

	movements, err := repository.GetMovementsByPatientID(
		ctx,
		patientID,
	)
	if err != nil {
		t.Fatalf("Failed to retrieve movements: %v", err)
	}

	if len(movements) != 1 {
		t.Fatalf(
			"Expected 1 movement, got %d",
			len(movements),
		)
	}

	if movements[0].ToLocation != "Records Department" {
		t.Errorf(
			"Expected destination Records Department, got %s",
			movements[0].ToLocation,
		)
	}

	t.Log("CreateMovement integration test passed!")
}

func stringPointer(value string) *string {
	return &value
}
func TestReceiveMovementIntegration(t *testing.T) {

	databaseURL := os.Getenv("TEST_DATABASE_URL")

	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatalf("Failed to parse database URL: %v", err)
	}

	if config.ConnConfig.Database != "hospital_test_db" {
		t.Fatal("Integration tests must use hospital_test_db")
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("Failed to ping database: %v", err)
	}

	var patientID int

	err = pool.QueryRow(
		ctx,
		`INSERT INTO patients (first_name, last_name)
		 VALUES ($1, $2)
		 RETURNING id`,
		"Receive",
		"TestPatient",
	).Scan(&patientID)

	if err != nil {
		t.Fatalf("Failed to create test patient: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cleanupCancel()

		_, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM file_movements WHERE patient_id = $1`,
			patientID,
		)
		if err != nil {
			t.Errorf("Failed to clean up movements: %v", err)
		}

		_, err = pool.Exec(
			cleanupCtx,
			`DELETE FROM patients WHERE id = $1`,
			patientID,
		)
		if err != nil {
			t.Errorf("Failed to clean up patient: %v", err)
		}
	})

	repository := NewRepository(pool)

	movement := FileMovement{
		PatientID:    patientID,
		FromLocation: "Reception",
		ToLocation:   "Records Department",
		SentBy:       stringPointer("Reception"),
	}

	createdMovement, err := repository.CreateMovement(ctx, movement)
	if err != nil {
		t.Fatalf("Failed to create movement: %v", err)
	}

	receivedMovement, err := repository.ReceiveMovement(
		ctx,
		createdMovement.ID,
		"Records Officer",
	)
	if err != nil {
		t.Fatalf("Failed to receive movement: %v", err)
	}

	if receivedMovement.Status != "received" {
		t.Errorf(
			"Expected status received, got %s",
			receivedMovement.Status,
		)
	}

	if receivedMovement.ReceivedBy == nil {
		t.Fatal("Expected received_by to be set")
	}

	if *receivedMovement.ReceivedBy != "Records Officer" {
		t.Errorf(
			"Expected Records Officer, got %s",
			*receivedMovement.ReceivedBy,
		)
	}

	if receivedMovement.ReceivedAt == nil {
		t.Error("Expected received_at to be set")
	}

	t.Log("ReceiveMovement integration test passed!")
}
