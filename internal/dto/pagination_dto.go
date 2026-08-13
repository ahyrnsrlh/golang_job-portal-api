package dto

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type PaginationQuery struct {
	Page  int
	Limit int
	Sort  string
	Order string
}

func ParsePagination(c *gin.Context) PaginationQuery {
	page := parseInt(c.DefaultQuery("page", "1"), 1)
	limit := parseInt(c.DefaultQuery("limit", "10"), 10)
	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")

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

func (p PaginationQuery) Offset() int {
	return (p.Page - 1) * p.Limit
}

func parseInt(s string, fallback int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return v
}
