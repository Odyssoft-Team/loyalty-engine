package events

import "time"

type Event struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenantId"`
	UserID    string    `json:"userId"`
	ActionKey string    `json:"actionKey"`
	CreatedAt time.Time `json:"createdAt"`
}

type CreateEventInput struct {
	TenantID  string `json:"tenantId"`
	UserID    string `json:"userId"`
	ActionKey string `json:"actionKey"`
}
