package table

import (
	"testing"

	"github.com/iridiumgo/iridium/core/table/config"
)

// -----------------------------------------------------------------------
// NewPaginationInfo
// -----------------------------------------------------------------------

func TestNewPaginationInfo_BasicCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		currentPage  int64
		totalRecords int64
		perPage      int64
		wantTotal    int64
		wantCurrent  int64
		wantHasPrev  bool
		wantHasNext  bool
		wantStart    int64
		wantEnd      int64
	}{
		{
			name:        "first page of many",
			currentPage: 1, totalRecords: 100, perPage: 10,
			wantTotal: 10, wantCurrent: 1,
			wantHasPrev: false, wantHasNext: true,
			wantStart: 1, wantEnd: 10,
		},
		{
			name:        "last page of many",
			currentPage: 10, totalRecords: 100, perPage: 10,
			wantTotal: 10, wantCurrent: 10,
			wantHasPrev: true, wantHasNext: false,
			wantStart: 91, wantEnd: 100,
		},
		{
			name:        "middle page",
			currentPage: 3, totalRecords: 100, perPage: 10,
			wantTotal: 10, wantCurrent: 3,
			wantHasPrev: true, wantHasNext: true,
			wantStart: 21, wantEnd: 30,
		},
		{
			name:        "single full page",
			currentPage: 1, totalRecords: 10, perPage: 10,
			wantTotal: 1, wantCurrent: 1,
			wantHasPrev: false, wantHasNext: false,
			wantStart: 1, wantEnd: 10,
		},
		{
			name:        "partial last page",
			currentPage: 2, totalRecords: 15, perPage: 10,
			wantTotal: 2, wantCurrent: 2,
			wantHasPrev: true, wantHasNext: false,
			wantStart: 11, wantEnd: 15,
		},
		{
			name:        "exactly one record",
			currentPage: 1, totalRecords: 1, perPage: 10,
			wantTotal: 1, wantCurrent: 1,
			wantHasPrev: false, wantHasNext: false,
			wantStart: 1, wantEnd: 1,
		},
		{
			name:        "zero records",
			currentPage: 1, totalRecords: 0, perPage: 10,
			wantTotal: 1, wantCurrent: 1,
			wantHasPrev: false, wantHasNext: false,
			wantStart: 1, wantEnd: 0,
		},
		{
			name:        "large dataset",
			currentPage: 50, totalRecords: 10000, perPage: 25,
			wantTotal: 400, wantCurrent: 50,
			wantHasPrev: true, wantHasNext: true,
			wantStart: 1226, wantEnd: 1250,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := NewPaginationInfo(tc.currentPage, tc.totalRecords, tc.perPage, nil, config.PaginationStyleFull)
			if p.TotalPages != tc.wantTotal {
				t.Errorf("TotalPages: got %d, want %d", p.TotalPages, tc.wantTotal)
			}
			if p.CurrentPage != tc.wantCurrent {
				t.Errorf("CurrentPage: got %d, want %d", p.CurrentPage, tc.wantCurrent)
			}
			if p.HasPrevious != tc.wantHasPrev {
				t.Errorf("HasPrevious: got %v, want %v", p.HasPrevious, tc.wantHasPrev)
			}
			if p.HasNext != tc.wantHasNext {
				t.Errorf("HasNext: got %v, want %v", p.HasNext, tc.wantHasNext)
			}
			if p.StartRecord != tc.wantStart {
				t.Errorf("StartRecord: got %d, want %d", p.StartRecord, tc.wantStart)
			}
			if p.EndRecord != tc.wantEnd {
				t.Errorf("EndRecord: got %d, want %d", p.EndRecord, tc.wantEnd)
			}
		})
	}
}

func TestNewPaginationInfo_ClampsBadInputs(t *testing.T) {
	t.Parallel()

	t.Run("page zero becomes 1", func(t *testing.T) {
		t.Parallel()
		p := NewPaginationInfo(0, 50, 10, nil, config.PaginationStyleFull)
		if p.CurrentPage != 1 {
			t.Errorf("expected CurrentPage=1, got %d", p.CurrentPage)
		}
	})

	t.Run("negative page becomes 1", func(t *testing.T) {
		t.Parallel()
		p := NewPaginationInfo(-5, 50, 10, nil, config.PaginationStyleFull)
		if p.CurrentPage != 1 {
			t.Errorf("expected CurrentPage=1, got %d", p.CurrentPage)
		}
	})

	t.Run("page beyond total clamped to last", func(t *testing.T) {
		t.Parallel()
		p := NewPaginationInfo(999, 50, 10, nil, config.PaginationStyleFull)
		if p.CurrentPage != 5 {
			t.Errorf("expected CurrentPage=5, got %d", p.CurrentPage)
		}
	})

	t.Run("perPage zero defaults to 10", func(t *testing.T) {
		t.Parallel()
		p := NewPaginationInfo(1, 50, 0, nil, config.PaginationStyleFull)
		if p.PerPage != 10 {
			t.Errorf("expected PerPage=10, got %d", p.PerPage)
		}
		if p.TotalPages != 5 {
			t.Errorf("expected TotalPages=5, got %d", p.TotalPages)
		}
	})

	t.Run("negative perPage defaults to 10", func(t *testing.T) {
		t.Parallel()
		p := NewPaginationInfo(1, 50, -1, nil, config.PaginationStyleFull)
		if p.PerPage != 10 {
			t.Errorf("expected PerPage=10, got %d", p.PerPage)
		}
	})
}

func TestNewPaginationInfo_RecordCounts(t *testing.T) {
	t.Parallel()

	t.Run("record counts are always stored", func(t *testing.T) {
		t.Parallel()
		p := NewPaginationInfo(1, 47, 10, nil, config.PaginationStyleFull)
		if p.TotalRecords != 47 {
			t.Errorf("TotalRecords: got %d, want 47", p.TotalRecords)
		}
		if p.PerPage != 10 {
			t.Errorf("PerPage: got %d, want 10", p.PerPage)
		}
	})

	t.Run("end record on partial last page", func(t *testing.T) {
		t.Parallel()
		// 47 records, 10 per page → last page has 7 records (41-47)
		p := NewPaginationInfo(5, 47, 10, nil, config.PaginationStyleFull)
		if p.StartRecord != 41 {
			t.Errorf("StartRecord: got %d, want 41", p.StartRecord)
		}
		if p.EndRecord != 47 {
			t.Errorf("EndRecord: got %d, want 47", p.EndRecord)
		}
	})

	t.Run("per page options stored", func(t *testing.T) {
		t.Parallel()
		opts := []uint{10, 25, 50}
		p := NewPaginationInfo(1, 100, 10, opts, config.PaginationStyleFull)
		if len(p.PerPageOptions) != 3 {
			t.Errorf("PerPageOptions length: got %d, want 3", len(p.PerPageOptions))
		}
	})
}

// -----------------------------------------------------------------------
// generatePageNumbers
// -----------------------------------------------------------------------

func TestGeneratePageNumbers_SinglePage(t *testing.T) {
	t.Parallel()
	p := NewPaginationInfo(1, 5, 10, nil, config.PaginationStyleFull)
	// Only 1 page → no page links shown
	if len(p.PageNumbers) != 0 {
		t.Errorf("expected 0 page links for single page, got %d", len(p.PageNumbers))
	}
}

func TestGeneratePageNumbers_FewPages(t *testing.T) {
	t.Parallel()

	t.Run("two pages shows both", func(t *testing.T) {
		t.Parallel()
		p := NewPaginationInfo(1, 20, 10, nil, config.PaginationStyleFull)
		if len(p.PageNumbers) != 2 {
			t.Errorf("expected 2 page links, got %d", len(p.PageNumbers))
		}
		assertCurrentPage(t, p.PageNumbers, 1)
	})

	t.Run("five pages shows all without ellipsis", func(t *testing.T) {
		t.Parallel()
		p := NewPaginationInfo(3, 50, 10, nil, config.PaginationStyleFull)
		// 5 pages total, current=3: should show 1,2,3,4,5 with no ellipsis
		assertNoEllipsis(t, p.PageNumbers)
		assertCurrentPage(t, p.PageNumbers, 3)
	})
}

func TestGeneratePageNumbers_ManyPages(t *testing.T) {
	t.Parallel()

	t.Run("near start shows ellipsis on right", func(t *testing.T) {
		t.Parallel()
		// 20 pages, current=1: shows 1,2,3,4,5,...,20
		p := NewPaginationInfo(1, 200, 10, nil, config.PaginationStyleFull)
		assertCurrentPage(t, p.PageNumbers, 1)
		assertFirstPage(t, p.PageNumbers, 1)
		assertLastPage(t, p.PageNumbers, 20)
		assertHasEllipsis(t, p.PageNumbers)
	})

	t.Run("near end shows ellipsis on left", func(t *testing.T) {
		t.Parallel()
		// 20 pages, current=20: shows 1,...,16,17,18,19,20
		p := NewPaginationInfo(20, 200, 10, nil, config.PaginationStyleFull)
		assertCurrentPage(t, p.PageNumbers, 20)
		assertFirstPage(t, p.PageNumbers, 1)
		assertLastPage(t, p.PageNumbers, 20)
		assertHasEllipsis(t, p.PageNumbers)
	})

	t.Run("middle shows ellipsis on both sides", func(t *testing.T) {
		t.Parallel()
		// 20 pages, current=10: shows 1,...,8,9,10,11,12,...,20
		p := NewPaginationInfo(10, 200, 10, nil, config.PaginationStyleFull)
		assertCurrentPage(t, p.PageNumbers, 10)
		assertFirstPage(t, p.PageNumbers, 1)
		assertLastPage(t, p.PageNumbers, 20)
		ellipses := countEllipses(p.PageNumbers)
		if ellipses != 2 {
			t.Errorf("expected 2 ellipses for middle page, got %d", ellipses)
		}
	})

	t.Run("page 2 of many no left ellipsis", func(t *testing.T) {
		t.Parallel()
		// page 2 of 20: start=1, end=4 (no gap from 1, so no ellipsis before 1)
		p := NewPaginationInfo(2, 200, 10, nil, config.PaginationStyleFull)
		// startPage=1 so first page is already in range, no leading ellipsis
		assertCurrentPage(t, p.PageNumbers, 2)
		assertFirstPage(t, p.PageNumbers, 1)
	})
}

func TestGeneratePageNumbers_CurrentPageMarked(t *testing.T) {
	t.Parallel()
	for _, currentPage := range []int64{1, 3, 5, 7, 10} {
		cp := currentPage
		t.Run("", func(t *testing.T) {
			t.Parallel()
			p := NewPaginationInfo(cp, 100, 10, nil, config.PaginationStyleFull)
			assertCurrentPage(t, p.PageNumbers, cp)
			// Only one page should be marked current
			count := 0
			for _, link := range p.PageNumbers {
				if link.IsCurrent {
					count++
				}
			}
			if count != 1 {
				t.Errorf("page %d: expected exactly 1 current page link, got %d", cp, count)
			}
		})
	}
}

func TestGeneratePageNumbers_NoNegativePages(t *testing.T) {
	t.Parallel()
	// Ellipsis is represented as Page=-1; actual page links should be >0
	p := NewPaginationInfo(10, 200, 10, nil, config.PaginationStyleFull)
	for _, link := range p.PageNumbers {
		if link.Page < -1 {
			t.Errorf("unexpected page value %d in page links", link.Page)
		}
		if link.Page == 0 {
			t.Errorf("got page link with value 0, which is invalid")
		}
	}
}

// -----------------------------------------------------------------------
// GetPaginationOptions
// -----------------------------------------------------------------------

func TestGetPaginationOptions(t *testing.T) {
	t.Parallel()

	t.Run("returns all options as string key/value pairs", func(t *testing.T) {
		t.Parallel()
		opts := []uint{10, 25, 50, 100}
		p := NewPaginationInfo(1, 100, 10, opts, config.PaginationStyleFull)
		om := p.GetPaginationOptions()
		if om.Len() != 4 {
			t.Errorf("expected 4 options, got %d", om.Len())
		}
		val, ok := om.Get("25")
		if !ok || val != "25" {
			t.Errorf("expected option '25'='25', got ok=%v val=%q", ok, val)
		}
	})

	t.Run("empty options returns empty map", func(t *testing.T) {
		t.Parallel()
		p := NewPaginationInfo(1, 100, 10, nil, config.PaginationStyleFull)
		om := p.GetPaginationOptions()
		if om.Len() != 0 {
			t.Errorf("expected 0 options, got %d", om.Len())
		}
	})
}

// -----------------------------------------------------------------------
// Helper assertions
// -----------------------------------------------------------------------

func assertCurrentPage(t *testing.T, links []PageLink, page int64) {
	t.Helper()
	for _, l := range links {
		if l.Page == page && l.IsCurrent {
			return
		}
	}
	t.Errorf("page %d not found as current in links: %v", page, links)
}

func assertFirstPage(t *testing.T, links []PageLink, page int64) {
	t.Helper()
	if len(links) == 0 || links[0].Page != page {
		t.Errorf("expected first link to be page %d, got %v", page, links)
	}
}

func assertLastPage(t *testing.T, links []PageLink, page int64) {
	t.Helper()
	if len(links) == 0 || links[len(links)-1].Page != page {
		t.Errorf("expected last link to be page %d, got %v", page, links)
	}
}

func assertHasEllipsis(t *testing.T, links []PageLink) {
	t.Helper()
	for _, l := range links {
		if l.Page == -1 {
			return
		}
	}
	t.Errorf("expected at least one ellipsis marker in links: %v", links)
}

func assertNoEllipsis(t *testing.T, links []PageLink) {
	t.Helper()
	for _, l := range links {
		if l.Page == -1 {
			t.Errorf("unexpected ellipsis in links: %v", links)
			return
		}
	}
}

func countEllipses(links []PageLink) int {
	n := 0
	for _, l := range links {
		if l.Page == -1 {
			n++
		}
	}
	return n
}

// -----------------------------------------------------------------------
// minInt64 / maxInt64 helpers
// -----------------------------------------------------------------------

func TestMinMaxInt64(t *testing.T) {
	t.Parallel()

	t.Run("minInt64 returns smaller", func(t *testing.T) {
		t.Parallel()
		if minInt64(3, 7) != 3 {
			t.Error("minInt64(3,7) should be 3")
		}
		if minInt64(7, 3) != 3 {
			t.Error("minInt64(7,3) should be 3")
		}
		if minInt64(5, 5) != 5 {
			t.Error("minInt64(5,5) should be 5")
		}
	})

	t.Run("maxInt64 returns larger", func(t *testing.T) {
		t.Parallel()
		if maxInt64(3, 7) != 7 {
			t.Error("maxInt64(3,7) should be 7")
		}
		if maxInt64(7, 3) != 7 {
			t.Error("maxInt64(7,3) should be 7")
		}
		if maxInt64(5, 5) != 5 {
			t.Error("maxInt64(5,5) should be 5")
		}
	})
}
