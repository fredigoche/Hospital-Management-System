package filetracking

import "context"

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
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
