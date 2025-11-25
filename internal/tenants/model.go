package tenants

import "time"

type TenantMode string

const (
	TenantModeClosed TenantMode = "closed"
	TenantModeShared TenantMode = "shared"
	TenantModeHybrid TenantMode = "hybrid"
)

type Tenant struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Code      string     `json:"code"`
	Mode      TenantMode `json:"mode"`
	Active    bool       `json:"active"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
