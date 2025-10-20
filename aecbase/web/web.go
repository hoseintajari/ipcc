package web

import (
	"strconv"

	"github.com/labstack/echo/v4"
)

// Pagination :
type Pagination struct {
	PageSize   int    `json:"page_size"`
	Page       int    `json:"page"`
	TotalCount int64  `json:"total_count"`
	Sort       string `json:"sort"`
	Limit      int    `json:"-"`
	Offset     int    `json:"-"`
}

// NewPagination :
func NewPagination(ctx echo.Context) Pagination {
	pageSize, err := strconv.Atoi(ctx.QueryParam("limit"))
	if err != nil {
		pageSize = 10
	}
	pageNumber, err := strconv.Atoi(ctx.QueryParam("page"))
	if err != nil {
		pageNumber = 1
	}
	sort := ctx.QueryParam("sort")
	return Pagination{
		Sort:     sort,
		PageSize: pageSize,
		Page:     pageNumber,
		Limit:    pageSize,
		Offset:   (pageNumber - 1) * pageSize,
	}
}
