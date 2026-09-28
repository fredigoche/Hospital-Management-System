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

func (s *Service) ReceiveMovement(ctx context.Context, id int) (FileMovement, error) {
	return s.repository.ReceiveMovement(ctx, id)
}
