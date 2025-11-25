package events

import (
	"fmt"
	"time"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

type CreateEventInput struct {
	TenantID  string `json:"tenantId"`
	UserID    string `json:"userId"`
	ActionKey string `json:"actionKey"`
}

func (s *Service) ListEvents() []Event {
	return s.repo.List()
}

func (s *Service) RegisterEvent(in CreateEventInput) Event {
	e := Event{
		ID:        fmt.Sprintf("e-%d", time.Now().UnixNano()),
		TenantID:  in.TenantID,
		UserID:    in.UserID,
		ActionKey: in.ActionKey,
		CreatedAt: time.Now().UTC(),
	}
	return s.repo.Create(e)
}
