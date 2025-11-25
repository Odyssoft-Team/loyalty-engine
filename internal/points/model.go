package points

type Balance struct {
	TenantID string `json:"tenantId"`
	UserID   string `json:"userId"`
	Points   int64  `json:"points"`
}
