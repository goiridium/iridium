package gormdriver_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/network/request"
	"gopkg.in/go-playground/assert.v1"
	"gorm.io/gorm"
)

func TestDBConnection(t *testing.T) {
	sqlDb := CreateTempSqlDB()
	model := BasicGormModel{}
	sqlDb.Save(&model)
	var count int64
	sqlDb.Model(&BasicGormModel{}).Count(&count)
	assert.NotEqual(t, count, 1)
}

func TestCreate(t *testing.T) {
	sqlDb := CreateTempSqlDB()
	gormdriver.SetGlobalDB(sqlDb)
	d := gormdriver.Get[BasicGormModel]()
	create, err := d.Create(&BasicGormModel{
		Name: "Joe",
		Age:  30,
	})
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, create.Name, "Joe")

	// Read model
	var savedModel BasicGormModel
	sqlDb.First(&savedModel)
	assert.Equal(t, create.Compare(&savedModel), true)
}

func TestUpdate(t *testing.T) {
	sqlDb := CreateTempSqlDB()
	gormdriver.SetGlobalDB(sqlDb)
	d := gormdriver.Get[BasicGormModel]()

	beforeUpdate := BasicGormModel{
		Name: "Joe",
		Age:  30,
	}

	sqlDb.Save(&beforeUpdate)
	var originalModel BasicGormModel
	sqlDb.First(&originalModel)
	assert.Equal(t, beforeUpdate.Compare(&originalModel), true)

	afterUpdate := BasicGormModel{
		Model: gorm.Model{
			ID: originalModel.ID,
		},
		Name: "Jane",
		Age:  25,
	}

	// Update the data
	r, err := d.Update(&BasicGormModel{
		Model: gorm.Model{
			ID: originalModel.ID,
		},
		Name: "Jane",
		Age:  25,
	})

	if err != nil {
		t.Fatal(err)
	}
	// Compare the returned model
	assert.Equal(t, r.Compare(&afterUpdate), true)

	// Compare the model from DB
	var savedModel BasicGormModel
	sqlDb.First(&savedModel)
	assert.Equal(t, afterUpdate.Compare(&savedModel), true)
}

func TestDelete(t *testing.T) {
	sqlDb := CreateTempSqlDB()
	gormdriver.SetGlobalDB(sqlDb)
	d := gormdriver.Get[BasicGormModel]()

	beforeDelete := BasicGormModel{
		Name: "Joe",
		Age:  30,
	}
	sqlDb.Create(&beforeDelete)

	var count int64
	sqlDb.Model(&BasicGormModel{}).Count(&count)

	// assert was committed
	assert.Equal(t, int64(1), count)

	// Delete model
	err := d.Delete(&beforeDelete)
	if err != nil {
		t.Fatal(err)
	}

	// Assert count after deletion
	sqlDb.Model(&BasicGormModel{}).Count(&count)
	assert.Equal(t, int64(0), count)
}

func TestBulkDelete(t *testing.T) {
	sqlDb := CreateTempSqlDB()
	gormdriver.SetGlobalDB(sqlDb)
	d := gormdriver.Get[BasicGormModel]()

	// create 3 models
	items := []BasicGormModel{
		{Name: "A", Age: 20},
		{Name: "B", Age: 30},
		{Name: "C", Age: 40},
	}
	sqlDb.Create(&items)

	// Verify insertion
	var count int64
	sqlDb.Model(&BasicGormModel{}).Count(&count)
	assert.Equal(t, int64(3), count)

	err := d.BulkDelete(items)
	if err != nil {
		t.Fatal(err)
	}

	// Verify count is zero
	sqlDb.Model(&BasicGormModel{}).Count(&count)
	assert.Equal(t, int64(0), count)
}

func TestListQuery(t *testing.T) {
	sqlDb := CreateTempSqlDB()
	gormdriver.SetGlobalDB(sqlDb)
	d := gormdriver.Get[BasicGormModel]()

	// create 3 models
	items := []BasicGormModel{
		{Name: "Larry", Age: 20, Job: "Developer"},
		{Name: "Albert", Age: 40, Job: "Manager"},
		{Name: "George", Age: 30, Job: "Engineer"},
	}
	sqlDb.Create(&items)

	var defaultColumns = ToDriverColumns([]TestColumn[BasicGormModel]{
		{
			Name: "Name",
		},
		{
			Name: "Age",
		},
	})

	t.Run("Basic query", func(t *testing.T) {
		ctx := NewColumnContext(request.TableRequest{
			Filters: make([]request.TableFilter, 0),
			Sort:    make([]request.TableSort, 0),
			Page:    1,
			PerPage: 10,
			Search:  "",
		})
		results, err := d.ListQuery(defaultColumns, nil, ctx)

		assert.Equal(t, err, nil)
		assert.Equal(t, results.Count, int64(len(items)))
		for i, row := range results.Rows {
			assert.Equal(t, row.Model.Compare(&items[i]), true)
		}
	})

	// Searching
	t.Run("Search query", func(t *testing.T) {
		var searchColumns = ToDriverColumns([]TestColumn[BasicGormModel]{
			{
				Name:             "Name",
				IsSearchableBool: true,
			},
			{
				Name:             "Age",
				IsSearchableBool: true,
			},
		})

		t.Run("Basic search", func(t *testing.T) {
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort:    make([]request.TableSort, 0),
				Page:    1,
				PerPage: 10,
				Search:  "George",
			})
			results, err := d.ListQuery(searchColumns, nil, ctx)

			assert.Equal(t, err, nil)
			assert.Equal(t, results.Count, int64(1))
			if !results.Rows[0].Model.Compare(&items[0]) {
				assert.Equal(t, results.Rows[0].Model.Compare(&items[2]), true)
			}
		})
		t.Run("Default search is a partial match", func(t *testing.T) {
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort:    make([]request.TableSort, 0),
				Page:    1,
				PerPage: 10,
				Search:  "org",
			})
			results, err := d.ListQuery(searchColumns, nil, ctx)

			assert.Equal(t, err, nil)
			assert.Equal(t, results.Count, int64(1))
			if !results.Rows[0].Model.Compare(&items[0]) {
				assert.Equal(t, results.Rows[0].Model.Compare(&items[2]), true)
			}
		})
		t.Run("Default search checks multiple columns and requires both to match", func(t *testing.T) {
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort:    make([]request.TableSort, 0),
				Page:    1,
				PerPage: 10,
				Search:  "e",
			})
			results, err := d.ListQuery(searchColumns, nil, ctx)

			assert.Equal(t, err, nil)
			assert.Equal(t, results.Count, int64(2))

			// Should only return last 2 rows, since 'e' is not present in name `Larry`
			if !results.Rows[0].Model.Compare(&items[1]) {
				assert.Equal(t, results.Rows[0].Model.Compare(&items[1]), true)
			}
			if !results.Rows[1].Model.Compare(&items[2]) {
				assert.Equal(t, results.Rows[0].Model.Compare(&items[1]), true)
			}
		})
		t.Run("multi-column search requires both rows to match", func(t *testing.T) {
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort:    make([]request.TableSort, 0),
				Page:    1,
				PerPage: 10,
				Search:  "e",
			})
			results, err := d.ListQuery(searchColumns, nil, ctx)

			assert.Equal(t, err, nil)
			assert.Equal(t, results.Count, int64(2))

			for _, row := range results.Rows {
				if row.Model.Name == "Larry" {
					t.Errorf("Larry should not have been returned with a search for `e`")
				}
			}
		})
		t.Run("Empty search returns all rows", func(t *testing.T) {
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort:    make([]request.TableSort, 0),
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			results, err := d.ListQuery(searchColumns, nil, ctx)
			assert.Equal(t, err, nil)
			assert.Equal(t, results.Count, int64(len(items)))
		})
	})

	// Sorting
	t.Run("Sorting", func(t *testing.T) {
		var sortColumns = ToDriverColumns([]TestColumn[BasicGormModel]{
			{
				Name:           "Name",
				IsSortableBool: true,
			},
			{
				Name:           "Age",
				IsSortableBool: true,
			},
		})
		t.Run("sort a single column ascending", func(t *testing.T) {
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort: []request.TableSort{
					{Column: "Name", Direction: enum.SORTASCENDING},
				},
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			results, err := d.ListQuery(sortColumns, nil, ctx)
			assert.Equal(t, err, nil)
			assert.Equal(t, results.Count, int64(len(items)))
			if !results.Rows[0].Model.Compare(&items[1]) ||
				!results.Rows[1].Model.Compare(&items[2]) ||
				!results.Rows[2].Model.Compare(&items[0]) {
				t.Errorf("Expected items to be sorted by name in ascending order")
			}
		})
		t.Run("sort a single column descending", func(t *testing.T) {
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort: []request.TableSort{
					{Column: "Name", Direction: enum.SORTDESCENDING},
				},
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			results, err := d.ListQuery(sortColumns, nil, ctx)
			assert.Equal(t, err, nil)
			assert.Equal(t, results.Count, int64(len(items)))
			if !results.Rows[0].Model.Compare(&items[0]) ||
				!results.Rows[1].Model.Compare(&items[2]) ||
				!results.Rows[2].Model.Compare(&items[1]) {
				t.Errorf("Expected items to be sorted by name in ascending order")
			}
		})
		t.Run("no sort returns insertion order", func(t *testing.T) {
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort: []request.TableSort{
					{Column: "Name", Direction: enum.SORTNONE},
				},
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			results, err := d.ListQuery(sortColumns, nil, ctx)
			assert.Equal(t, err, nil)
			assert.Equal(t, results.Count, int64(len(items)))
			if !results.Rows[0].Model.Compare(&items[0]) ||
				!results.Rows[1].Model.Compare(&items[1]) ||
				!results.Rows[2].Model.Compare(&items[2]) {
				t.Errorf("Expected items to be sorted by name in ascending order")
			}
		})
		t.Run("can have custom sorting callback", func(t *testing.T) {
			var executedCallback = false

			var verifyCount int64
			sqlDb.Model(&BasicGormModel{}).Count(&verifyCount)
			assert.Equal(t, int64(3), verifyCount)

			var sortColumns = ToDriverColumns([]TestColumn[BasicGormModel]{
				{
					Name:                     "Name",
					IsSortableBool:           true,
					UsingCustomSortQueryBool: true,
					GetSortQueryFn: func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
						query.Where("1 = 0") // kill all results.
						executedCallback = true
					},
				},
			})
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort: []request.TableSort{
					{Column: "Name", Direction: enum.SORTASCENDING},
				},
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			results, err := d.ListQuery(sortColumns, nil, ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(results.Rows) != 0 {
				t.Fatalf("Expected no results, got %d", results.Count)
			}
			if !executedCallback {
				t.Error("Expected custom sort callback to be executed")
			}
		})
		t.Run("custom sorting callback not executed for non-targeted column", func(t *testing.T) {
			var executedCallback = false

			var verifyCount int64
			sqlDb.Model(&BasicGormModel{}).Count(&verifyCount)
			assert.Equal(t, int64(3), verifyCount)

			var sortColumns = ToDriverColumns([]TestColumn[BasicGormModel]{
				{
					Name:                     "Name",
					IsSortableBool:           true,
					UsingCustomSortQueryBool: true,
					GetSortQueryFn: func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
						query.Where("1 = 0") // kill all results.
						executedCallback = true
					},
				},
			})
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort: []request.TableSort{
					{Column: "Age", Direction: enum.SORTASCENDING}, // Set to age which doesnt have that callback
				},
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			results, err := d.ListQuery(sortColumns, nil, ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(results.Rows) == 0 {
				t.Fatalf("Expected results, got %d", results.Count)
			}
			if executedCallback {
				t.Error("Expected custom sort callback to be NOT be executed")
			}
		})
		t.Run("non-marked callback (bool = false) does not run", func(t *testing.T) {
			var executedCallback = false

			var verifyCount int64
			sqlDb.Model(&BasicGormModel{}).Count(&verifyCount)
			assert.Equal(t, int64(3), verifyCount)

			var sortColumns = ToDriverColumns([]TestColumn[BasicGormModel]{
				{
					Name:                     "Name",
					IsSortableBool:           true,
					UsingCustomSortQueryBool: false,
					GetSortQueryFn: func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
						query.Where("1 = 0") // kill all results.
						executedCallback = true
					},
				},
			})
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort: []request.TableSort{
					{Column: "Name", Direction: enum.SORTASCENDING},
				},
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			results, err := d.ListQuery(sortColumns, nil, ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(results.Rows) == 0 {
				t.Fatalf("Expected results, got %d", results.Count)
			}
			if executedCallback {
				t.Error("Expected custom sort callback to be NOT be executed")
			}
		})
		t.Run("invalid callback issues warning and falls back to default", func(t *testing.T) {
			var sortColumns = ToDriverColumns([]TestColumn[BasicGormModel]{
				{
					Name:                     "Name",
					IsSortableBool:           true,
					UsingCustomSortQueryBool: true,
					GetSortQueryFn: func() { // Invalid fn signature
					},
				},
			})
			ctx := NewColumnContext(request.TableRequest{
				Filters: make([]request.TableFilter, 0),
				Sort: []request.TableSort{
					{Column: "Name", Direction: enum.SORTASCENDING},
				},
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			assert.PanicMatches(t, func() {
				_, _ = d.ListQuery(sortColumns, nil, ctx)
			}, "[ASSERT FAILED] You've misconfigured your sort query callback! Falling back to default sort query implementation. Your callback must EXACTLY match your definition")
		})
	})

	t.Run("Filters", func(t *testing.T) {
		t.Run("Basic Filter callback", func(t *testing.T) {
			filters := ToDriverFilters([]TestFilter[BasicGormModel]{
				{Name: "Name", UsingCustomQueryCallbackBool: true, QueryCallback: func(query *gorm.DB, ctx *context.FilterQueryContext) {
					query.Where("name = ?", ctx.Value)
				}},
			})

			ctx := NewColumnContext(request.TableRequest{
				Filters: []request.TableFilter{
					{Name: "Name", Value: "Larry"},
				},
				Sort:    make([]request.TableSort, 0),
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			results, err := d.ListQuery(defaultColumns, filters, ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(results.Rows) != 1 {
				t.Fatalf("Expected 1 result, got %d", len(results.Rows))
			}
			if !results.Rows[0].Model.Compare(&items[0]) {
				t.Errorf("Expected Larry, got %s", results.Rows[0].Model.Name)
			}
		})
		t.Run("Multiple filters run sequentially based on filter list ordering from request", func(t *testing.T) {
			var order string = ""
			filters := ToDriverFilters([]TestFilter[BasicGormModel]{
				{Name: "Name", UsingCustomQueryCallbackBool: true, QueryCallback: func(query *gorm.DB, ctx *context.FilterQueryContext) {
					query.Where("name = ?", ctx.Value)
					order += "n"
				}},
				{Name: "Age", UsingCustomQueryCallbackBool: true, QueryCallback: func(query *gorm.DB, ctx *context.FilterQueryContext) {
					query.Where("age = ?", ctx.Value)
					order += "a"
				}},
			})

			// test first order
			ctx := NewColumnContext(request.TableRequest{
				Filters: []request.TableFilter{
					{Name: "Name", Value: "Larry"},
					{Name: "Age", Value: "20"},
				},
				Sort:    make([]request.TableSort, 0),
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			_, err := d.ListQuery(defaultColumns, filters, ctx)
			if err != nil {
				t.Fatal(err)
			}
			if order != "na" {
				t.Errorf("Expected filter callbacks in order")
			}

			// test second order
			order = ""
			ctx = NewColumnContext(request.TableRequest{
				Filters: []request.TableFilter{
					{Name: "Age", Value: "20"},
					{Name: "Name", Value: "Larry"},
				},
				Sort:    make([]request.TableSort, 0),
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			_, err = d.ListQuery(defaultColumns, filters, ctx)
			if err != nil {
				t.Fatal(err)
			}
			if order != "an" {
				t.Errorf("Expected filter callbacks in order")
			}
		})
		t.Run("Filters are skipped on empty values", func(t *testing.T) {
			var runs int = 0
			filters := ToDriverFilters([]TestFilter[BasicGormModel]{
				{Name: "Name", UsingCustomQueryCallbackBool: true, QueryCallback: func(query *gorm.DB, ctx *context.FilterQueryContext) {
					query.Where("name = ?", ctx.Value)
					runs += 1
				}},
				{Name: "Age", UsingCustomQueryCallbackBool: true, QueryCallback: func(query *gorm.DB, ctx *context.FilterQueryContext) {
					query.Where("age = ?", ctx.Value)
					runs += 1
				}},
			})

			ctx := NewColumnContext(request.TableRequest{
				Filters: []request.TableFilter{
					{Name: "Name", Value: ""},
					{Name: "Age", Value: ""},
				},
				Sort:    make([]request.TableSort, 0),
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			results, err := d.ListQuery(defaultColumns, filters, ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(results.Rows) != 3 {
				t.Fatalf("Expected 3 results, got %d", len(results.Rows))
			}
			if runs != 0 {
				t.Errorf("Expected 0 filter callbacks to run, got %d", runs)
			}
		})

		t.Run("Invalid filter callback issues warning", func(t *testing.T) {
			filters := ToDriverFilters([]TestFilter[BasicGormModel]{
				{Name: "Name", UsingCustomQueryCallbackBool: true, QueryCallback: func() {}}, // Misconfigured!
			})

			ctx := NewColumnContext(request.TableRequest{
				Filters: []request.TableFilter{
					{Name: "Name", Value: "Larry"},
				},
				Sort:    make([]request.TableSort, 0),
				Page:    1,
				PerPage: 10,
				Search:  "",
			})
			assert.PanicMatches(t, func() {
				_, _ = d.ListQuery(defaultColumns, filters, ctx)
			}, "[ASSERT FAILED] You've misconfigured your filter query callback! Your callback must EXACTLY match your definition.")
		})
	})
}
