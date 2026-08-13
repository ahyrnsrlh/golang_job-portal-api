package handler

import (
	"errors"
	"strconv"

	"job-application-api/internal/dto"
	"job-application-api/internal/response"
	"job-application-api/internal/service"

	"github.com/gin-gonic/gin"
)

// CompanyHandler handles all company-related HTTP requests.
type CompanyHandler struct {
	companyService service.CompanyService
}

func NewCompanyHandler(companyService service.CompanyService) *CompanyHandler {
	return &CompanyHandler{companyService: companyService}
}

// GetAll handles GET /api/v1/companies
// Query params: ?search=google&location=jakarta&page=1&limit=10&sort=name&order=asc
func (h *CompanyHandler) GetAll(c *gin.Context) {
	filter := dto.CompanyFilter{
		Search:   c.Query("search"),
		Location: c.Query("location"),
	}
	pagination := dto.ParsePagination(c)

	companies, total, err := h.companyService.GetAll(filter, pagination)
	if err != nil {
		response.InternalServerError(c, "failed to retrieve companies")
		return
	}

	// Calculate total pages — use integer ceiling division
	totalPages := int(total) / pagination.Limit
	if int(total)%pagination.Limit != 0 {
		totalPages++
	}

	response.Paginated(c, "companies retrieved successfully", companies, response.PaginationMeta{
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		Total:      total,
		TotalPages: totalPages,
	})
}

// GetByID handles GET /api/v1/companies/:id
func (h *CompanyHandler) GetByID(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid company id", nil)
		return
	}

	company, err := h.companyService.GetByID(id)
	if err != nil {
		if errors.Is(err, service.ErrCompanyNotFound) {
			response.NotFound(c, "company not found")
			return
		}
		response.InternalServerError(c, "failed to retrieve company")
		return
	}

	response.Success(c, "company retrieved successfully", company)
}

// Create handles POST /api/v1/companies (admin only)
func (h *CompanyHandler) Create(c *gin.Context) {
	var req dto.CreateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body", err.Error())
		return
	}
	if errs := dto.Validate(&req); errs != nil {
		response.BadRequest(c, "validation failed", errs)
		return
	}

	company, err := h.companyService.Create(&req)
	if err != nil {
		response.InternalServerError(c, "failed to create company")
		return
	}

	response.Created(c, "company created successfully", company)
}

// Update handles PUT /api/v1/companies/:id (admin only)
func (h *CompanyHandler) Update(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid company id", nil)
		return
	}

	var req dto.UpdateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body", err.Error())
		return
	}
	if errs := dto.Validate(&req); errs != nil {
		response.BadRequest(c, "validation failed", errs)
		return
	}

	company, err := h.companyService.Update(id, &req)
	if err != nil {
		if errors.Is(err, service.ErrCompanyNotFound) {
			response.NotFound(c, "company not found")
			return
		}
		response.InternalServerError(c, "failed to update company")
		return
	}

	response.Success(c, "company updated successfully", company)
}

// Delete handles DELETE /api/v1/companies/:id (admin only)
func (h *CompanyHandler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid company id", nil)
		return
	}

	if err := h.companyService.Delete(id); err != nil {
		if errors.Is(err, service.ErrCompanyNotFound) {
			response.NotFound(c, "company not found")
			return
		}
		response.InternalServerError(c, "failed to delete company")
		return
	}

	response.Success(c, "company deleted successfully", nil)
}

// parseUintParam extracts a named URL parameter and converts it to uint.
// Returns an error if the parameter is missing, zero, or not a valid number.
func parseUintParam(c *gin.Context, param string) (uint, error) {
	val, err := strconv.ParseUint(c.Param(param), 10, 64)
	if err != nil || val == 0 {
		return 0, errors.New("invalid id")
	}
	return uint(val), nil
}
