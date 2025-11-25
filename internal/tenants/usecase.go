package tenants

import (
	"fmt"
	"strings"
	"time"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

type CreateTenantInput struct {
	Name string     `json:"name"`
	Mode TenantMode `json:"mode"`
}

func (s *Service) ListTenants() []Tenant {
	return s.repo.List()
}

func (s *Service) CreateTenant(in CreateTenantInput) Tenant {
	id := fmt.Sprintf("t-%d", time.Now().UnixNano())
	code := strings.ToLower(strings.ReplaceAll(in.Name, " ", "-"))
	if in.Mode == "" {
		in.Mode = TenantModeClosed
	}

	t := Tenant{
		ID:   id,
		Name: in.Name,
		Code: code,
		Mode: in.Mode,
	}

	return s.repo.Create(t)
}
