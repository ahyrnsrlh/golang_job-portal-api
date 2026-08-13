package dto

// ─── Company Request DTOs ──────────────────────────────────────────────────────

type CreateCompanyRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=255"`
	Description string `json:"description" validate:"max=5000"`
	Website     string `json:"website" validate:"omitempty,url,max=255"`
	Location    string `json:"location" validate:"max=255"`
}

type UpdateCompanyRequest struct {
	Name        string `json:"name" validate:"omitempty,min=2,max=255"`
	Description string `json:"description" validate:"max=5000"`
	Website     string `json:"website" validate:"omitempty,url,max=255"`
	Location    string `json:"location" validate:"max=255"`
}

// ─── Company Response DTOs ─────────────────────────────────────────────────────

type CompanyResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Website     string `json:"website"`
	Location    string `json:"location"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// ─── Company Filter ────────────────────────────────────────────────────────────

// CompanyFilter holds search/filter params for listing companies.
// Extracted from query string: ?search=google&location=jakarta
type CompanyFilter struct {
	Search   string // search by name
	Location string // filter by location
}
