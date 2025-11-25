package shared

import (
	"net/http/httptest"
	"testing"
)

func TestNewPaginationParams(t *testing.T) {
	tests := []struct {
		name             string
		page             int
		pageSize         int
		expectedPage     int
		expectedPageSize int
	}{
		{"defaults for zero", 0, 0, DefaultPage, DefaultPageSize},
		{"defaults for negative", -1, -1, DefaultPage, DefaultPageSize},
		{"valid values", 2, 20, 2, 20},
		{"max page size exceeded", 1, 200, 1, MaxPageSize},
		{"page zero", 0, 10, DefaultPage, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := NewPaginationParams(tt.page, tt.pageSize)
			if params.Page != tt.expectedPage {
				t.Errorf("Page = %d, want %d", params.Page, tt.expectedPage)
			}
			if params.PageSize != tt.expectedPageSize {
				t.Errorf("PageSize = %d, want %d", params.PageSize, tt.expectedPageSize)
			}
		})
	}
}

func TestPaginationParams_Offset(t *testing.T) {
	tests := []struct {
		page     int
		pageSize int
		expected int
	}{
		{1, 10, 0},
		{2, 10, 10},
		{3, 10, 20},
		{1, 20, 0},
		{5, 20, 80},
	}

	for _, tt := range tests {
		params := NewPaginationParams(tt.page, tt.pageSize)
		offset := params.Offset()
		if offset != tt.expected {
			t.Errorf("Offset() for page=%d, pageSize=%d = %d, want %d",
				tt.page, tt.pageSize, offset, tt.expected)
		}
	}
}

func TestPaginationParamsFromRequest(t *testing.T) {
	tests := []struct {
		name             string
		query            string
		expectedPage     int
		expectedPageSize int
	}{
		{"no params", "", DefaultPage, DefaultPageSize},
		{"page only", "?page=2", 2, DefaultPageSize},
		{"page_size only", "?page_size=25", DefaultPage, 25},
		{"both params", "?page=3&page_size=50", 3, 50},
		{"invalid page", "?page=abc", DefaultPage, DefaultPageSize},
		{"invalid page_size", "?page_size=abc", DefaultPage, DefaultPageSize},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test"+tt.query, nil)
			params := PaginationParamsFromRequest(req)

			if params.Page != tt.expectedPage {
				t.Errorf("Page = %d, want %d", params.Page, tt.expectedPage)
			}
			if params.PageSize != tt.expectedPageSize {
				t.Errorf("PageSize = %d, want %d", params.PageSize, tt.expectedPageSize)
			}
		})
	}
}

func TestNewPaginatedResponse(t *testing.T) {
	items := []string{"a", "b", "c"}
	params := NewPaginationParams(1, 10)

	response := NewPaginatedResponse(items, 25, params)

	if len(response.Items) != 3 {
		t.Errorf("Items length = %d, want 3", len(response.Items))
	}
	if response.Total != 25 {
		t.Errorf("Total = %d, want 25", response.Total)
	}
	if response.Page != 1 {
		t.Errorf("Page = %d, want 1", response.Page)
	}
	if response.PageSize != 10 {
		t.Errorf("PageSize = %d, want 10", response.PageSize)
	}
	if response.TotalPages != 3 {
		t.Errorf("TotalPages = %d, want 3", response.TotalPages)
	}
}

func TestNewPaginatedResponse_NilItems(t *testing.T) {
	var items []string
	params := NewPaginationParams(1, 10)

	response := NewPaginatedResponse(items, 0, params)

	if response.Items == nil {
		t.Error("Items should not be nil")
	}
	if len(response.Items) != 0 {
		t.Errorf("Items length = %d, want 0", len(response.Items))
	}
}

func TestNewPaginatedResponse_TotalPagesCalculation(t *testing.T) {
	tests := []struct {
		total            int
		pageSize         int
		expectedTotPages int
	}{
		{0, 10, 0},
		{1, 10, 1},
		{10, 10, 1},
		{11, 10, 2},
		{100, 10, 10},
		{101, 10, 11},
	}

	for _, tt := range tests {
		params := NewPaginationParams(1, tt.pageSize)
		response := NewPaginatedResponse([]string{}, tt.total, params)

		if response.TotalPages != tt.expectedTotPages {
			t.Errorf("TotalPages for total=%d, pageSize=%d = %d, want %d",
				tt.total, tt.pageSize, response.TotalPages, tt.expectedTotPages)
		}
	}
}
