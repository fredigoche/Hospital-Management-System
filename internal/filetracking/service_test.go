package filetracking

import (
	"context"
	"testing"
)

type FakeRepository struct {
	createdMovement    FileMovement
	receivedID         int
	receivedBy         string
	historyPatientID   int
	currentLocation    string
	cancelledID        int
	cancelledBy        string
	cancellationReason string
}

func (f *FakeRepository) CreateMovement(ctx context.Context, movement FileMovement) (FileMovement, error) {
	f.createdMovement = movement
	return movement, nil
}

func (f *FakeRepository) ReceiveMovement(ctx context.Context, id int, receivedBy string) (FileMovement, error) {
	f.receivedID = id
	f.receivedBy = receivedBy

	return FileMovement{
		ID:         id,
		Status:     "received",
		ReceivedBy: &receivedBy,
	}, nil
}

func (f *FakeRepository) GetMovementsByPatientID(ctx context.Context, patientID int) ([]FileMovement, error) {
	f.historyPatientID = patientID

	return []FileMovement{
		{
			ID:           17,
			PatientID:    patientID,
			FromLocation: "Records",
			ToLocation:   "Doctor",
			Status:       "received",
		},
	}, nil
}

func (f *FakeRepository) GetCurrentLocation(ctx context.Context, patientID int) (string, error) {
	f.currentLocation = "Doctor"
	return f.currentLocation, nil
}

func (f *FakeRepository) CancelMovement(ctx context.Context, id int, cancelledBy string, reason string) (FileMovement, error) {
	f.cancelledID = id
	f.cancelledBy = cancelledBy
	f.cancellationReason = reason

	return FileMovement{
		ID:                 id,
		Status:             "cancelled",
		CancelledBy:        &cancelledBy,
		CancellationReason: &reason,
	}, nil
}

func TestCreateMovement(t *testing.T) {
	fakeRepo := &FakeRepository{}

	service := NewService(fakeRepo)

	movement := FileMovement{
		PatientID:    14,
		FromLocation: "Records",
		ToLocation:   "Doctor",
	}

	result, err := service.CreateMovement(context.Background(), movement)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if result.PatientID != 14 {
		t.Errorf("Expected patient ID 14, got %d", result.PatientID)
	}

	if fakeRepo.createdMovement.ToLocation != "Doctor" {
		t.Errorf("Expected destination Doctor, got %s", fakeRepo.createdMovement.ToLocation)
	}
}
func TestReceiveMovement(t *testing.T) {
	fakeRepo := &FakeRepository{}
	service := NewService(fakeRepo)

	result, err := service.ReceiveMovement(
		context.Background(),
		17,
		"Test Officer",
	)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if result.ID != 17 {
		t.Errorf("Expected movement ID 17, got %d", result.ID)
	}

	if result.Status != "received" {
		t.Errorf("Expected status received, got %s", result.Status)
	}

	if fakeRepo.receivedID != 17 {
		t.Errorf("Expected ID 17, got %d", fakeRepo.receivedID)
	}

	if fakeRepo.receivedBy != "Test Officer" {
		t.Errorf("Expected Test Officer, got %s", fakeRepo.receivedBy)
	}
}
func TestGetMovementsByPatientID(t *testing.T) {
	fakeRepo := &FakeRepository{}
	service := NewService(fakeRepo)

	result, err := service.GetMovementsByPatientID(
		context.Background(),
		14,
	)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("Expected 1 movement, got %d", len(result))
	}

	if result[0].PatientID != 14 {
		t.Errorf("Expected patient ID 14, got %d", result[0].PatientID)
	}

	if result[0].Status != "received" {
		t.Errorf("Expected status received, got %s", result[0].Status)
	}

	if fakeRepo.historyPatientID != 14 {
		t.Errorf("Expected patient ID 14, got %d", fakeRepo.historyPatientID)
	}
}
func TestGetCurrentLocation(t *testing.T) {
	fakeRepo := &FakeRepository{}
	service := NewService(fakeRepo)

	result, err := service.GetCurrentLocation(
		context.Background(),
		14,
	)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if result != "Doctor" {
		t.Errorf("Expected location Doctor, got %s", result)
	}

	if fakeRepo.currentLocation != "Doctor" {
		t.Errorf("Expected Doctor, got %s", fakeRepo.currentLocation)
	}
}
func TestCancelMovement(t *testing.T) {
	fakeRepo := &FakeRepository{}
	service := NewService(fakeRepo)

	result, err := service.CancelMovement(
		context.Background(),
		17,
		"Test Officer",
		"Testing cancellation",
	)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if result.ID != 17 {
		t.Errorf("Expected movement ID 17, got %d", result.ID)
	}

	if result.Status != "cancelled" {
		t.Errorf("Expected status cancelled, got %s", result.Status)
	}

	if fakeRepo.cancelledID != 17 {
		t.Errorf("Expected ID 17, got %d", fakeRepo.cancelledID)
	}

	if fakeRepo.cancelledBy != "Test Officer" {
		t.Errorf("Expected Test Officer, got %s", fakeRepo.cancelledBy)
	}

	if fakeRepo.cancellationReason != "Testing cancellation" {
		t.Errorf("Unexpected cancellation reason: %s", fakeRepo.cancellationReason)
	}
}
