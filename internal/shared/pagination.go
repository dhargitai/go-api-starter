package shared

import (
	"net/http"
	"strconv"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 10
	MaxPageSize     = 100
)

// PaginationParams holds pagination query parameters.
type PaginationParams struct {
	Page     int `json:"page" example:"1"`
	PageSize int `json:"page_size" example:"10"`
}

// NewPaginationParams creates PaginationParams with defaults and validation.
func NewPaginationParams(page, pageSize int) PaginationParams {
	if page < 1 {
		page = DefaultPage
	}
	if pageSize < 1 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	return PaginationParams{Page: page, PageSize: pageSize}
}

// PaginationParamsFromRequest extracts pagination params from HTTP request.
func PaginationParamsFromRequest(r *http.Request) PaginationParams {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	return NewPaginationParams(page, pageSize)
}

// Offset calculates the database offset.
func (p PaginationParams) Offset() int {
	return (p.Page - 1) * p.PageSize
}

// Limit returns the page size (alias for clarity in queries).
func (p PaginationParams) Limit() int {
	return p.PageSize
}

// PaginatedResponse is a generic paginated response wrapper.
// @Description Paginated response with items and metadata
type PaginatedResponse[T any] struct {
	Items      []T `json:"items"`
	Total      int `json:"total" example:"100"`
	Page       int `json:"page" example:"1"`
	PageSize   int `json:"page_size" example:"10"`
	TotalPages int `json:"total_pages" example:"10"`
}

// NewPaginatedResponse creates a new paginated response.
func NewPaginatedResponse[T any](items []T, total int, params PaginationParams) PaginatedResponse[T] {
	totalPages := 0
	if params.PageSize > 0 {
		totalPages = (total + params.PageSize - 1) / params.PageSize
	}

	// Ensure items is never nil for consistent JSON output
	if items == nil {
		items = make([]T, 0)
	}

	return PaginatedResponse[T]{
		Items:      items,
		Total:      total,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalPages: totalPages,
	}
}
