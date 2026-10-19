package staff

import "context"

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) CreateStaff(ctx context.Context, staff Staff) (Staff, error) {
	return s.repository.CreateStaff(ctx, staff)
}

func (s *Service) GetStaff(ctx context.Context) ([]Staff, error) {
	return s.repository.GetStaff(ctx)

}
func (s *Service) GetStaffByID(ctx context.Context, id int) (Staff, error) {
	return s.repository.GetStaffByID(ctx, id)
}
func (s *Service) SearchStaff(ctx context.Context, query string) ([]Staff, error) {
	return s.repository.SearchStaff(ctx, query)
}

func (s *Service) UpdateStaff(ctx context.Context, id int, person Staff) (Staff, error) {
	return s.repository.UpdateStaff(ctx, id, person)
}
