package drivers

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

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

// --- 2. The Specialized Driver ---

// JobArrayDriver is a highly specialized, non-generic driver for the Job struct.
type JobArrayDriver struct {
	data   *[]Job
	name   string
	nextID uint
}

func NewJobArrayDriver(data *[]Job) *JobArrayDriver {
	var maxID uint = 0

	if data != nil {
		d := *data
		for i := range d {
			if id := d[i].GetId(); id > maxID {
				maxID = id
			}
		}
	}

	return &JobArrayDriver{
		data:   data,
		name:   "job-array-optimized",
		nextID: maxID + 1,
	}
}

// --- 3. High-Performance Query Pipeline ---

// ListQuery is the main entry point for data retrieval.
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

	// 2. Apply filters to indices (minimal copying of int)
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

	// 6. Final conversion (only for the paginated rows)
	for _, index := range paginatedIndices {
		// Use the index to pull the model from the master data slice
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
			// ID filter is usually handled by a dedicated method or a range filter,
			// but we include it here for generic case handling
			case "Id":
				fieldStr = strconv.FormatUint(uint64(item.Id), 10)
			default:
				// Skip unknown fields
				continue
			}

			// Apply simple case-insensitive substring match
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

		// Check all searchable string fields directly (no reflection)
		// We assume Name and Role are searchable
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

	// Copy indices, not models
	sortedIndices := make([]int, len(indices))
	copy(sortedIndices, indices)

	data := *d.data

	for _, sortData := range ctx.TableRequest.Sort {
		if sortData.Direction == enum.SORTNONE {
			continue
		}

		sort.Slice(sortedIndices, func(i, j int) bool {
			// Get the actual model values using the sorted indices
			itemI := data[sortedIndices[i]]
			itemJ := data[sortedIndices[j]]

			// Use a switch on the column name for direct, type-safe comparison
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
				// If column is unknown, assume no change
				return false
			}
		})
		break // Only apply first sort
	}

	return sortedIndices
}

// applyPagination uses index slicing (FAST)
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

// convertToRow is now specialized and fast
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
			strValue = "" // Unknown column
		}
		rowData = append(rowData, strValue)
	}

	return driver.ListQueryResultRow[Job]{
		ID:    rowID,
		Data:  rowData,
		Model: *item,
	}
}

// --- 4. CRUD Operations (Adapted for Job) ---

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

func (d *JobArrayDriver) GetName() string            { return d.name }
func (d *JobArrayDriver) GetType() driver.DriverType { return driver.ArrayDriver }
func (d *JobArrayDriver) SupportsFiltering() bool    { return true }
func (d *JobArrayDriver) SupportsSearching() bool    { return true }
func (d *JobArrayDriver) SupportsSorting() bool      { return true }
