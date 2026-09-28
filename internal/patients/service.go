package patients

import "context"

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) CreatePatient(ctx context.Context, patient Patient) (Patient, error) {
	return s.repository.CreatePatient(ctx, patient)
}

func (s *Service) GetPatients(ctx context.Context) ([]Patient, error) {
	return s.repository.GetPatients(ctx)
}
func (s *Service) GetPatientByID(ctx context.Context, id int) (Patient, error) {
	return s.repository.GetPatientByID(ctx, id)
}

func (s *Service) SearchPatients(ctx context.Context, query string) ([]Patient, error) {
	return s.repository.SearchPatients(ctx, query)
}
func (s *Service) UpdatePatient(ctx context.Context, id int, patient Patient) (Patient, error) {
	return s.repository.UpdatePatient(ctx, id, patient)
}
