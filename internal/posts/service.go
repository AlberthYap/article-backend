package posts

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req CreateRequest) (int64, error) {
	return s.repo.Create(req)
}

func (s *Service) List(limit, offset int) ([]Post, error) {
	return s.repo.List(limit, offset)
}

func (s *Service) GetByID(id int) (Post, error) {
	return s.repo.GetByID(id)
}

func (s *Service) Update(id int, req UpdateRequest) (int64, error) {
	return s.repo.Update(id, req)
}

func (s *Service) Delete(id int) (int64, error) {
	return s.repo.Delete(id)
}
