package table

import (
	"fmt"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

const PAGINATION_ENDPOINT = "/table/pagination"

type PaginationConcrete struct {
	CurrentPage  int64  // Current page number (1-based)
	TotalPages   int64  // Total number of pages
	TotalRecords int64  // Total number of records
	PerPage      int64  // Records per page
	HasPrevious  bool   // Whether there's a previous page
	HasNext      bool   // Whether there's a next page
	StartRecord  int64  // Starting record number for current page
	EndRecord    int64  // Ending record number for current page
	BasePath     string // Base URL path for links (e.g., "/users")
	HXTarget     string

	// For generating page links efficiently
	PageNumbers []PageLink // Slice of page numbers to display
}

// PageLink represents a single page link
type PageLink struct {
	Page      int64  // Page number
	IsCurrent bool   // Whether this is the current page
	URL       string // Full URL for the page
}

// NewPaginationInfo creates a new pagination info struct
func NewPaginationInfo(currentPage, totalRecords int64, perPage int64, tableSlug string) *PaginationConcrete {
	if currentPage < 1 {
		currentPage = 1
	}
	if perPage < 1 {
		perPage = 10
	}

	totalPages := (totalRecords + perPage - 1) / perPage // Ceiling division
	if totalPages < 1 {
		totalPages = 1
	}

	// Ensure current page is within bounds
	if currentPage > totalPages {
		currentPage = totalPages
	}

	startRecord := (currentPage-1)*perPage + 1
	endRecord := currentPage * perPage
	if endRecord > totalRecords {
		endRecord = totalRecords
	}

	p := &PaginationConcrete{
		CurrentPage:  currentPage,
		TotalPages:   totalPages,
		TotalRecords: totalRecords,
		PerPage:      perPage,
		HasPrevious:  currentPage > 1,
		HasNext:      currentPage < totalPages,
		StartRecord:  startRecord,
		EndRecord:    endRecord,
		BasePath:     tableSlug,
		HXTarget:     tableSlug + PAGINATION_ENDPOINT,
	}

	p.PageNumbers = p.generatePageNumbers()
	return p
}

// generatePageNumbers creates the page numbers to display
// Uses a sliding window approach to show relevant pages
func (p *PaginationConcrete) generatePageNumbers() []PageLink {
	var pageNumbers []PageLink

	// Don't show pagination if only one page
	if p.TotalPages <= 1 {
		return pageNumbers
	}

	// Configuration for how many page numbers to show
	const (
		maxVisible int64 = 5 // Maximum number of page links to show
		sidePages  int64 = 2 // Number of pages to show on each side of current
	)

	var startPage int64
	var endPage int64
	startPage = p.CurrentPage - sidePages
	endPage = p.CurrentPage + sidePages

	// Adjust bounds
	if startPage < 1 {
		startPage = 1
		endPage = minInt64(maxVisible, p.TotalPages)
	}
	if endPage > p.TotalPages {
		endPage = p.TotalPages
		startPage = maxInt64(1, p.TotalPages-maxVisible+1)
	}

	// Always show first page if not in range
	if startPage > 1 {
		pageNumbers = append(
			pageNumbers, PageLink{
				Page:      1,
				IsCurrent: false,
				URL:       p.pageURL(1),
			},
		)

		// Add ellipsis if there's a gap
		if startPage > 2 {
			pageNumbers = append(
				pageNumbers, PageLink{
					Page:      -1, // Special marker for ellipsis
					IsCurrent: false,
					URL:       "",
				},
			)
		}
	}

	// Add the main page range
	for i := startPage; i <= endPage; i++ {
		pageNumbers = append(
			pageNumbers, PageLink{
				Page:      i,
				IsCurrent: i == p.CurrentPage,
				URL:       p.pageURL(i),
			},
		)
	}

	// Always show last page if not in range
	if endPage < p.TotalPages {
		// Add ellipsis if there's a gap
		if endPage < p.TotalPages-1 {
			pageNumbers = append(
				pageNumbers, PageLink{
					Page:      -1, // Special marker for ellipsis
					IsCurrent: false,
					URL:       "",
				},
			)
		}

		pageNumbers = append(
			pageNumbers, PageLink{
				Page:      p.TotalPages,
				IsCurrent: false,
				URL:       p.pageURL(p.TotalPages),
			},
		)
	}

	return pageNumbers
}

// pageURL generates the URL for a specific page
func (p *PaginationConcrete) pageURL(page int64) string {
	if page == 1 {
		return p.BasePath // First page often doesn't need ?page=1
	}
	return fmt.Sprintf("%s?page=%d", p.BasePath, page)
}

// PreviousURL returns the URL for the previous page
func (p *PaginationConcrete) PreviousURL() string {
	if !p.HasPrevious {
		return ""
	}
	return p.pageURL(p.CurrentPage - 1)
}

// NextURL returns the URL for the next page
func (p *PaginationConcrete) NextURL() string {
	if !p.HasNext {
		return ""
	}
	return p.pageURL(p.CurrentPage + 1)
}

// Helper functions
func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func (p *PaginationConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TablePagination, p)

}
