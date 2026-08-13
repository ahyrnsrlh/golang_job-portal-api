package dto

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// PaginationQuery holds pagination and sorting parameters extracted from
// query string: ?page=1&limit=10&sort=created_at&order=desc
//
// Go concept: We parse query params manually rather than relying on binding
// tags because we need to apply defaults and clamp values (e.g., limit cannot
// be 0 or 10000).
type PaginationQuery struct {
	Page  int    // Current page number (1-indexed)
	Limit int    // Items per page
	Sort  string // Column to sort by
	Order string // "asc" or "desc"
}

// ParsePagination extracts and sanitizes pagination parameters from a
// Gin request. It applies sensible defaults and clamps limit to max 100.
func ParsePagination(c *gin.Context) PaginationQuery {
	page := parseInt(c.DefaultQuery("page", "1"), 1)
	limit := parseInt(c.DefaultQuery("limit", "10"), 10)
	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")

	// Clamp values to safe ranges
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if order != "asc" && order != "desc" {
		order = "desc"
	}

	return PaginationQuery{
		Page:  page,
		Limit: limit,
		Sort:  sort,
		Order: order,
	}
}

// Offset calculates the SQL OFFSET from page and limit.
// Page 1 = offset 0, Page 2 = offset limit, etc.
func (p PaginationQuery) Offset() int {
	return (p.Page - 1) * p.Limit
}

// parseInt parses a string to int, returning fallback on parse error.
func parseInt(s string, fallback int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return v
}
