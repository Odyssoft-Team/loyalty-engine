package points

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

type AddPointsInput struct {
	TenantID string `json:"tenantId"`
	UserID   string `json:"userId"`
	Points   int64  `json:"points"`
}

func (s *Service) GetBalance(tenantID, userID string) Balance {
	return s.repo.Get(tenantID, userID)
}

func (s *Service) AddPoints(in AddPointsInput) Balance {
	b := s.repo.Get(in.TenantID, in.UserID)
	b.Points += in.Points
	if b.Points < 0 {
		b.Points = 0
	}
	return s.repo.Save(b)
}
