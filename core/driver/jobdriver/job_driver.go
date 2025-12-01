package jobdriver

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
)

// --- 1. The Concrete Model ---

// Job implements core.Model
type Job struct {
	Id             uint
	Name           string
	Role           string
	YearsOfService int
}

func (j Job) GetId() uint {
	return j.Id
}

// Function types specifically for Job (removed generics from aliases)
type JobFilterQuery func(data []Job, ctx *context.FilterQueryContext) []Job
type JobSearchQuery func(data []Job, ctx *context.ColumnSearchQueryContext) []Job
type JobSortQuery func(data []Job, ctx *context.ColumnSortQueryContext) []Job

// --- 2. The Specialized Driver ---

// JobArrayDriver is now a concrete struct. No type parameters here.
type JobArrayDriver struct {
	data   *[]Job
	name   string
	nextID uint
}

// Compile-time check to ensure JobArrayDriver implements IDriver[Job]
var _ driver.IDriver[Job] = (*JobArrayDriver)(nil)

func NewJobArrayDriver() *JobArrayDriver {
	batch.RegisterTypesForDriver[Job, JobSearchQuery, JobSortQuery, JobFilterQuery]()

	// Initialize with dummy data
	jobs := make([]Job, 0, 10_000_000)
	for i := range 10_000_000 {
		x := uint(i)
		jobs = append(jobs, Job{
			Id:             x,
			Name:           fmt.Sprintf("Job %d", i),
			Role:           fmt.Sprintf("Role %d", i),
			YearsOfService: i,
		})
	}

	var maxID uint = 0
	if len(jobs) > 0 {
		for i := range jobs {
			if id := jobs[i].GetId(); id > maxID {
				maxID = id
			}
		}
	}

	return &JobArrayDriver{
		data:   &jobs,
		name:   "job-array-optimized",
		nextID: maxID + 1,
	}
}

// --- 3. High-Performance Query Pipeline ---

// ListQuery implements IDriver[Job].ListQuery
// Note: columns is now []driver.IDriverColumn[Job], not [T]
func (d *JobArrayDriver) ListQuery(columns []driver.IDriverColumn[Job], filters []driver.IDriverFilter[Job], ctx *context.ColumnContext) (*driver.ListQueryResult[Job], error) {
	if d.data == nil {
		return nil, fmt.Errorf("no data source initialized")
	}

	// 1. Initialize Indices: Create an index map from 0 to N-1
	dataLen := len(*d.data)
	indices := make([]int, dataLen)
	for i := 0; i < dataLen; i++ {
		indices[i] = i
	}

	rawColumns, idColumnExists := d.getRawColumns(columns)

	// 2. Apply filters to indices
	filteredIndices := d.applyFilters(indices, ctx)

	// 3. Apply search to indices
	filteredIndices = d.applySearch(filteredIndices, ctx)

	// 4. Apply sorting to indices
	filteredIndices = d.applySorting(filteredIndices, ctx)

	totalCount := len(filteredIndices)

	// 5. Apply pagination to indices
	paginatedIndices := d.applyPagination(filteredIndices, ctx)

	result := &driver.ListQueryResult[Job]{
		Columns: rawColumns,
		Rows:    make([]driver.ListQueryResultRow[Job], 0, len(paginatedIndices)),
		Count:   int64(totalCount),
		Page:    int64(ctx.TableRequest.Page),
		Limit:   ctx.TableRequest.PerPage,
	}

	// 6. Final conversion
	for _, index := range paginatedIndices {
		row := d.convertToRow(&(*d.data)[index], rawColumns, idColumnExists)
		result.Rows = append(result.Rows, row)
	}

	return result, nil
}

// applyFilters uses direct field access (FAST)
func (d *JobArrayDriver) applyFilters(indices []int, ctx *context.ColumnContext) []int {
	if len(ctx.TableRequest.Filters) == 0 {
		return indices
	}

	data := *d.data
	filteredIndices := make([]int, 0, len(indices))

	for _, index := range indices {
		item := data[index]
		matchesAllFilters := true

		for _, filterData := range ctx.TableRequest.Filters {
			if filterData.Value == "" {
				continue
			}

			// Direct Field Access using switch
			var fieldStr string
			switch filterData.Name {
			case "Name":
				fieldStr = item.Name
			case "Role":
				fieldStr = item.Role
			case "Id":
				fieldStr = strconv.FormatUint(uint64(item.Id), 10)
			default:
				continue
			}

			if !strings.Contains(strings.ToLower(fieldStr), strings.ToLower(filterData.Value)) {
				matchesAllFilters = false
				break
			}
		}

		if matchesAllFilters {
			filteredIndices = append(filteredIndices, index)
		}
	}
	return filteredIndices
}

// applySearch uses direct field access (FAST)
func (d *JobArrayDriver) applySearch(indices []int, ctx *context.ColumnContext) []int {
	if ctx.TableRequest.Search == "" {
		return indices
	}

	data := *d.data
	filteredIndices := make([]int, 0, len(indices))
	searchTerm := strings.ToLower(ctx.TableRequest.Search)

	for _, index := range indices {
		item := data[index]
		matchesSearch := false

		if strings.Contains(strings.ToLower(item.Name), searchTerm) {
			matchesSearch = true
		} else if strings.Contains(strings.ToLower(item.Role), searchTerm) {
			matchesSearch = true
		}

		if matchesSearch {
			filteredIndices = append(filteredIndices, index)
		}
	}
	return filteredIndices
}

// applySorting uses direct field access (FAST)
func (d *JobArrayDriver) applySorting(indices []int, ctx *context.ColumnContext) []int {
	if len(ctx.TableRequest.Sort) == 0 {
		return indices
	}

	sortedIndices := make([]int, len(indices))
	copy(sortedIndices, indices)

	data := *d.data

	for _, sortData := range ctx.TableRequest.Sort {
		if sortData.Direction == enum.SORTNONE {
			continue
		}

		sort.Slice(sortedIndices, func(i, j int) bool {
			itemI := data[sortedIndices[i]]
			itemJ := data[sortedIndices[j]]

			switch sortData.Column {
			case "Name":
				if sortData.Direction == enum.SORTASCENDING {
					return itemI.Name < itemJ.Name
				}
				return itemI.Name > itemJ.Name
			case "Role":
				if sortData.Direction == enum.SORTASCENDING {
					return itemI.Role < itemJ.Role
				}
				return itemI.Role > itemJ.Role
			case "YearsOfService":
				if sortData.Direction == enum.SORTASCENDING {
					return itemI.YearsOfService < itemJ.YearsOfService
				}
				return itemI.YearsOfService > itemJ.YearsOfService
			case "Id":
				if sortData.Direction == enum.SORTASCENDING {
					return itemI.Id < itemJ.Id
				}
				return itemI.Id > itemJ.Id
			default:
				return false
			}
		})
		break
	}

	return sortedIndices
}

func (d *JobArrayDriver) applyPagination(indices []int, ctx *context.ColumnContext) []int {
	offset := ctx.TableRequest.PerPage * (ctx.TableRequest.Page - 1)
	if offset >= len(indices) {
		return []int{}
	}

	end := offset + ctx.TableRequest.PerPage
	if end > len(indices) {
		end = len(indices)
	}

	return indices[offset:end]
}

func (d *JobArrayDriver) convertToRow(item *Job, rawColumns []string, idColumnExists bool) driver.ListQueryResultRow[Job] {
	rowID := strconv.FormatUint(uint64(item.Id), 10)
	rowData := make([]string, 0, len(rawColumns))

	for _, colName := range rawColumns {
		if colName == "ID" && !idColumnExists {
			continue
		}

		var strValue string
		switch colName {
		case "Id":
			strValue = rowID
		case "Name":
			strValue = item.Name
		case "Role":
			strValue = item.Role
		case "YearsOfService":
			strValue = strconv.Itoa(item.YearsOfService)
		default:
			strValue = ""
		}
		rowData = append(rowData, strValue)
	}

	return driver.ListQueryResultRow[Job]{
		ID:    rowID,
		Data:  rowData,
		Model: *item,
	}
}

// --- 4. CRUD Operations (Concrete *Job implementation) ---

func (d *JobArrayDriver) FindByID(id string) (*Job, error) {
	if d.data == nil {
		return nil, fmt.Errorf("no data source")
	}

	targetID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid ID format: %v", err)
	}

	data := *d.data
	for i := range data {
		if uint64(data[i].GetId()) == targetID {
			return &data[i], nil
		}
	}
	return nil, fmt.Errorf("item with ID %s not found", id)
}

func (d *JobArrayDriver) Create(v *Job) (*Job, error) {
	if v == nil || d.data == nil {
		return nil, fmt.Errorf("invalid args")
	}

	if v.Id == 0 {
		v.Id = d.nextID
		d.nextID++
	} else {
		if v.Id >= d.nextID {
			d.nextID = v.Id + 1
		}
	}

	*d.data = append(*d.data, *v)
	return v, nil
}

func (d *JobArrayDriver) Update(v *Job) (*Job, error) {
	if v == nil || d.data == nil {
		return nil, fmt.Errorf("invalid args")
	}

	id := v.Id
	data := *d.data

	for i := range data {
		if data[i].Id == id {
			(*d.data)[i] = *v
			return v, nil
		}
	}
	return nil, fmt.Errorf("item with ID %d not found", id)
}

func (d *JobArrayDriver) Upsert(v *Job) (*Job, error) {
	if v == nil {
		return nil, fmt.Errorf("model is nil")
	}
	if v.Id == 0 {
		return d.Create(v)
	}
	_, err := d.Update(v)
	if err == nil {
		return v, nil
	}
	return d.Create(v)
}

func (d *JobArrayDriver) Delete(v *Job) error {
	if v == nil || d.data == nil {
		return fmt.Errorf("invalid args")
	}

	id := v.Id
	data := *d.data

	for i := range data {
		if data[i].Id == id {
			*d.data = append(data[:i], data[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("item with ID %d not found", id)
}

// BulkDelete accepts []Job, not []T
func (d *JobArrayDriver) BulkDelete(vs []Job) error {
	if d.data == nil || len(vs) == 0 {
		return nil
	}

	toDelete := make(map[uint]struct{}, len(vs))
	for i := range vs {
		toDelete[vs[i].Id] = struct{}{}
	}

	data := *d.data
	n := 0
	for _, item := range data {
		if _, found := toDelete[item.Id]; !found {
			data[n] = item
			n++
		}
	}

	*d.data = data[:n]
	return nil
}

// --- 5. Required Framework Methods ---

// Note: Input columns is []driver.IDriverColumn[Job]
func (d *JobArrayDriver) getRawColumns(columns []driver.IDriverColumn[Job]) ([]string, bool) {
	var rawColumns []string
	idColumnExists := false
	for _, c := range columns {
		if c.GetKey() == "ID" {
			idColumnExists = true
		}
		rawColumns = append(rawColumns, c.GetKey())
	}
	if !idColumnExists {
		rawColumns = append([]string{"ID"}, rawColumns...)
	}
	return rawColumns, idColumnExists
}

func (d *JobArrayDriver) GetName() string         { return d.name }
func (d *JobArrayDriver) SupportsFiltering() bool { return true }
func (d *JobArrayDriver) SupportsSearching() bool { return true }
func (d *JobArrayDriver) SupportsSorting() bool   { return true }

func init() {
	// Registered with concrete functional types
	batch.RegisterTypesForDriver[Job, JobSearchQuery, JobSortQuery, JobFilterQuery]()
}
