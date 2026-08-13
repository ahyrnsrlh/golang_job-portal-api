package handler

import (
	"errors"
	"strconv"

	"job-application-api/internal/dto"
	"job-application-api/internal/response"
	"job-application-api/internal/service"

	"github.com/gin-gonic/gin"
)

// JobHandler handles all job-related HTTP requests.
type JobHandler struct {
	jobService service.JobService
}

func NewJobHandler(jobService service.JobService) *JobHandler {
	return &JobHandler{jobService: jobService}
}

// GetAll handles GET /api/v1/jobs
// Supports: ?search=engineer&status=open&employment_type=full_time&company_id=1&location=jakarta
//           &page=1&limit=10&sort=created_at&order=desc
func (h *JobHandler) GetAll(c *gin.Context) {
	// Parse company_id filter from query string
	var companyID uint
	if cidStr := c.Query("company_id"); cidStr != "" {
		if cid, err := strconv.ParseUint(cidStr, 10, 64); err == nil {
			companyID = uint(cid)
		}
	}

	filter := dto.JobFilter{
		Search:         c.Query("search"),
		Status:         c.Query("status"),
		EmploymentType: c.Query("employment_type"),
		CompanyID:      companyID,
		Location:       c.Query("location"),
	}
	pagination := dto.ParsePagination(c)

	jobs, total, err := h.jobService.GetAll(filter, pagination)
	if err != nil {
		response.InternalServerError(c, "failed to retrieve jobs")
		return
	}

	totalPages := int(total) / pagination.Limit
	if int(total)%pagination.Limit != 0 {
		totalPages++
	}

	response.Paginated(c, "jobs retrieved successfully", jobs, response.PaginationMeta{
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		Total:      total,
		TotalPages: totalPages,
	})
}

// GetByID handles GET /api/v1/jobs/:id
func (h *JobHandler) GetByID(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid job id", nil)
		return
	}

	job, err := h.jobService.GetByID(id)
	if err != nil {
		if errors.Is(err, service.ErrJobNotFound) {
			response.NotFound(c, "job not found")
			return
		}
		response.InternalServerError(c, "failed to retrieve job")
		return
	}

	response.Success(c, "job retrieved successfully", job)
}

// Create handles POST /api/v1/jobs (admin only)
func (h *JobHandler) Create(c *gin.Context) {
	var req dto.CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body", err.Error())
		return
	}
	if errs := dto.Validate(&req); errs != nil {
		response.BadRequest(c, "validation failed", errs)
		return
	}

	job, err := h.jobService.Create(&req)
	if err != nil {
		if errors.Is(err, service.ErrCompanyNotFound) {
			response.BadRequest(c, "company not found", nil)
			return
		}
		response.InternalServerError(c, "failed to create job")
		return
	}

	response.Created(c, "job created successfully", job)
}

// Update handles PUT /api/v1/jobs/:id (admin only)
func (h *JobHandler) Update(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid job id", nil)
		return
	}

	var req dto.UpdateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body", err.Error())
		return
	}
	if errs := dto.Validate(&req); errs != nil {
		response.BadRequest(c, "validation failed", errs)
		return
	}

	job, err := h.jobService.Update(id, &req)
	if err != nil {
		if errors.Is(err, service.ErrJobNotFound) {
			response.NotFound(c, "job not found")
			return
		}
		response.InternalServerError(c, "failed to update job")
		return
	}

	response.Success(c, "job updated successfully", job)
}

// Delete handles DELETE /api/v1/jobs/:id (admin only)
func (h *JobHandler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid job id", nil)
		return
	}

	if err := h.jobService.Delete(id); err != nil {
		if errors.Is(err, service.ErrJobNotFound) {
			response.NotFound(c, "job not found")
			return
		}
		response.InternalServerError(c, "failed to delete job")
		return
	}

	response.Success(c, "job deleted successfully", nil)
}
