package filetracking

import "context"

type MovementRepository interface {
	CreateMovement(ctx context.Context, movement FileMovement) (FileMovement, error)
	ReceiveMovement(ctx context.Context, id int, receivedBy string) (FileMovement, error)
	GetMovementsByPatientID(ctx context.Context, patientID int) ([]FileMovement, error)
	GetCurrentLocation(ctx context.Context, patientID int) (string, error)
	CancelMovement(ctx context.Context, id int, cancelledBy string, reason string) (FileMovement, error)
}

type Service struct {
	repository MovementRepository
}

func NewService(repository MovementRepository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) CreateMovement(ctx context.Context, movement FileMovement) (FileMovement, error) {
	return s.repository.CreateMovement(ctx, movement)
}

func (s *Service) ReceiveMovement(ctx context.Context, id int, receivedBy string) (FileMovement, error) {
	return s.repository.ReceiveMovement(ctx, id, receivedBy)
}

func (s *Service) GetMovementsByPatientID(ctx context.Context, patientID int) ([]FileMovement, error) {
	return s.repository.GetMovementsByPatientID(ctx, patientID)
}

func (s *Service) GetCurrentLocation(ctx context.Context, patientID int) (string, error) {
	return s.repository.GetCurrentLocation(ctx, patientID)
}

func (s *Service) CancelMovement(ctx context.Context, id int, cancelledBy string, reason string) (FileMovement, error) {
	return s.repository.CancelMovement(ctx, id, cancelledBy, reason)
}
