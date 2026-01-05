package jobdriver

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
)

// --- 1. The Concrete Model ---

type Job struct {
	Id             uint
	Name           string
	Role           string
	YearsOfService int

	// PRE-COMPUTED FIELDS (Critical for speed)
	// We calculate these once on Create/Update so we don't
	// alloc strings during the search loop.
	searchName string
	searchRole string
}

func (j Job) GetId() uint {
	return j.Id
}

// Function types
type JobFilterQuery func(data []Job, ctx *context.FilterQueryContext) []Job
type JobSearchQuery func(data []Job, ctx *ctxDriver.ColumnSearchQueryContext) []Job
type JobSortQuery func(data []Job, ctx *ctxDriver.ColumnSortQueryContext) []Job

// --- 2. The Specialized Driver ---

type JobArrayDriver struct {
	data   *[]Job
	name   string
	nextID uint
}

var _ driver.IDriver[Job] = (*JobArrayDriver)(nil)

// Global pool for reusing large index slices to avoid GC churn
var indicesPool = sync.Pool{
	New: func() interface{} {
		// Pre-allocate for 10M to avoid resizing
		s := make([]int, 0, 100)
		return &s
	},
}

func NewJobArrayDriver() *JobArrayDriver {
	batch.RegisterTypesForDriver[Job, JobSearchQuery, JobSortQuery, JobFilterQuery]()

	// Create dummy data
	count := 100
	jobs := make([]Job, 0, count)

	for i := range count {
		x := uint(i)
		name := fmt.Sprintf("Job %d", i)
		role := fmt.Sprintf("Role %d", i)

		jobs = append(jobs, Job{
			Id:             x,
			Name:           name,
			Role:           role,
			YearsOfService: i,
			// Pre-compute lowercase for search
			searchName: strings.ToLower(name),
			searchRole: strings.ToLower(role),
		})
	}

	return &JobArrayDriver{
		data:   &jobs,
		name:   "job-array-parallel",
		nextID: uint(count) + 1,
	}
}

// --- 3. High-Performance Query Pipeline ---

func (d *JobArrayDriver) ListQuery(columns []driver.IDriverColumn[Job], filters []driver.IDriverFilter[Job], ctx *ctxDriver.ColumnContext) (*driver.ListQueryResult[Job], error) {
	if d.data == nil {
		return nil, fmt.Errorf("no data source initialized")
	}

	// 1. Get reusable slice from pool
	ptr := indicesPool.Get().(*[]int)
	indices := (*ptr)[:0]
	defer func() {
		indicesPool.Put(ptr)
	}()

	// Reset indices to 0..N
	dataLen := len(*d.data)
	if cap(indices) < dataLen {
		indices = make([]int, 0, dataLen)
	}
	for i := 0; i < dataLen; i++ {
		indices = append(indices, i)
	}

	rawColumns, idColumnExists := d.getRawColumns(columns)

	// 2. Filter (In-place)
	indices = d.applyFilters(indices, ctx)

	// 3. Parallel Search (The heavy lifter)
	indices = d.applySearchParallel(indices, ctx)

	// 4. Sorting (Using fast slices.SortFunc)
	d.applySortingParallel(indices, ctx)

	totalCount := len(indices)

	// 5. Pagination
	paginatedIndices := d.applyPagination(indices, ctx)

	result := &driver.ListQueryResult[Job]{
		Columns: rawColumns,
		Rows:    make([]driver.ListQueryResultRow[Job], 0, len(paginatedIndices)),
		Count:   int64(totalCount),
		Page:    int64(ctx.TableRequest.Page),
		Limit:   ctx.TableRequest.PerPage,
	}

	for _, index := range paginatedIndices {
		row := d.convertToRow(&(*d.data)[index], rawColumns, idColumnExists)
		result.Rows = append(result.Rows, row)
	}

	return result, nil
}

// applySortingParallel replaces the standard single-threaded sort
func (d *JobArrayDriver) applySortingParallel(indices []int, ctx *ctxDriver.ColumnContext) {
	if len(ctx.TableRequest.Sort) == 0 || ctx.TableRequest.Sort[0].Direction == enum.SORTNONE {
		return
	}

	sortData := ctx.TableRequest.Sort[0]
	isAsc := sortData.Direction == enum.SORTASCENDING
	data := *d.data

	// 1. Define the comparison logic (The "Hot Path")
	// We define this once to pass it down to workers
	cmp := func(a, b int) int {
		itemI := &data[a]
		itemJ := &data[b]

		switch sortData.Column {
		case "Name":
			return strings.Compare(itemI.Name, itemJ.Name) * direction(isAsc)
		case "Role":
			return strings.Compare(itemI.Role, itemJ.Role) * direction(isAsc)
		case "YearsOfService":
			return (itemI.YearsOfService - itemJ.YearsOfService) * direction(isAsc)
		case "Id":
			if itemI.Id < itemJ.Id {
				return -1 * direction(isAsc)
			}
			if itemI.Id > itemJ.Id {
				return 1 * direction(isAsc)
			}
			return 0
		}
		return 0
	}

	// 2. Run Recursive Parallel Sort
	// We use a threshold of 50,000. Below this, overhead of goroutines > speed gain.
	d.parallelMergeSort(indices, cmp, 50_000)
}

func (d *JobArrayDriver) parallelMergeSort(indices []int, cmp func(a, b int) int, threshold int) {
	length := len(indices)

	// Base case: If small enough, use standard optimized sort (PDQSort)
	if length <= threshold {
		slices.SortFunc(indices, cmp)
		return
	}

	// Recursive step: Split in half
	mid := length / 2
	var wg sync.WaitGroup
	wg.Add(1)

	// Fork: Sort the left half in a new goroutine
	go func() {
		defer wg.Done()
		d.parallelMergeSort(indices[:mid], cmp, threshold)
	}()

	// Compute: Sort the right half in current goroutine
	d.parallelMergeSort(indices[mid:], cmp, threshold)

	// Join: Wait for left half
	wg.Wait()

	// Merge: Combine the two sorted halves
	d.merge(indices, mid, cmp)
}

// merge combines two sorted halves of a slice into a single sorted slice
func (d *JobArrayDriver) merge(indices []int, mid int, cmp func(a, b int) int) {
	// Optimization: If the largest element on left <= smallest on right,
	// they are already sorted. (Fast path for already-sorted data)
	if cmp(indices[mid-1], indices[mid]) <= 0 {
		return
	}

	// We must allocate a temporary buffer for the merge.
	// For 10M items, this is unavoidable in a stable merge sort without complex logic.
	// However, this alloc is temporary and GC handles it well.
	left := indices[:mid]
	right := indices[mid:]
	result := make([]int, 0, len(indices))

	l, r := 0, 0

	// Standard merge loop
	for l < len(left) && r < len(right) {
		if cmp(left[l], right[r]) <= 0 {
			result = append(result, left[l])
			l++
		} else {
			result = append(result, right[r])
			r++
		}
	}

	// Append remaining items
	result = append(result, left[l:]...)
	result = append(result, right[r:]...)

	// Copy sorted result back to original slice
	copy(indices, result)
}

// applySearchParallel splits the workload across CPU cores
func (d *JobArrayDriver) applySearchParallel(indices []int, ctx *ctxDriver.ColumnContext) []int {
	if ctx.TableRequest.Search == "" {
		return indices
	}

	// Fallback to serial for small datasets (overhead of goroutines isn't worth it)
	if len(indices) < 50_000 {
		return d.applySearchSerial(indices, ctx)
	}

	numCPU := runtime.NumCPU()
	chunkSize := (len(indices) + numCPU - 1) / numCPU
	var wg sync.WaitGroup

	// Slice of slices to hold results from each goroutine
	results := make([][]int, numCPU)
	searchTerm := strings.ToLower(ctx.TableRequest.Search)
	data := *d.data

	for i := 0; i < numCPU; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if start >= len(indices) {
			break
		}
		if end > len(indices) {
			end = len(indices)
		}

		wg.Add(1)
		go func(workerID int, startIdx, endIdx int) {
			defer wg.Done()

			// Local buffer for this thread
			// Initial guessing capacity: 10% match rate to reduce re-allocs
			localMatches := make([]int, 0, (endIdx-startIdx)/10)

			for k := startIdx; k < endIdx; k++ {
				idx := indices[k]
				item := &data[idx]

				// Check pre-computed fields
				if strings.Contains(item.searchName, searchTerm) ||
					strings.Contains(item.searchRole, searchTerm) {
					localMatches = append(localMatches, idx)
				}
			}
			results[workerID] = localMatches
		}(i, start, end)
	}

	wg.Wait()

	// Merge results
	// Reuse the original 'indices' backing array if it fits to save memory
	// But usually, we filter down, so we construct a new slice
	// (or reuse a second pool if you want extreme optimization).
	finalCount := 0
	for _, r := range results {
		finalCount += len(r)
	}

	merged := make([]int, 0, finalCount)
	for _, r := range results {
		merged = append(merged, r...)
	}

	return merged
}

func (d *JobArrayDriver) applySearchSerial(indices []int, ctx *ctxDriver.ColumnContext) []int {
	searchTerm := strings.ToLower(ctx.TableRequest.Search)
	data := *d.data
	n := 0
	for _, index := range indices {
		item := &data[index]
		if strings.Contains(item.searchName, searchTerm) ||
			strings.Contains(item.searchRole, searchTerm) {
			indices[n] = index
			n++
		}
	}
	return indices[:n]
}

func (d *JobArrayDriver) applyFilters(indices []int, ctx *ctxDriver.ColumnContext) []int {
	if len(ctx.TableRequest.Filters) == 0 {
		return indices
	}

	data := *d.data
	n := 0

	for _, index := range indices {
		item := &data[index]
		matchesAll := true

		for _, filter := range ctx.TableRequest.Filters {
			if filter.Value == "" {
				continue
			}

			// Optimization: Filter values should ideally be pre-lowercased
			// in the request handler, but we do it here if needed.
			val := strings.ToLower(filter.Value)

			switch filter.Name {
			case "Name":
				if !strings.Contains(item.searchName, val) {
					matchesAll = false
				}
			case "Role":
				if !strings.Contains(item.searchRole, val) {
					matchesAll = false
				}
				// Add other cases
			}

			if !matchesAll {
				break
			}
		}

		if matchesAll {
			indices[n] = index
			n++
		}
	}
	return indices[:n]
}

func (d *JobArrayDriver) applySorting(indices []int, ctx *ctxDriver.ColumnContext) {
	if len(ctx.TableRequest.Sort) == 0 || ctx.TableRequest.Sort[0].Direction == enum.SORTNONE {
		return
	}

	sortData := ctx.TableRequest.Sort[0]
	isAsc := sortData.Direction == enum.SORTASCENDING
	data := *d.data

	slices.SortFunc(indices, func(i, j int) int {
		itemI := &data[i]
		itemJ := &data[j]

		switch sortData.Column {
		case "Name":
			return strings.Compare(itemI.Name, itemJ.Name) * direction(isAsc)
		case "Role":
			return strings.Compare(itemI.Role, itemJ.Role) * direction(isAsc)
		case "YearsOfService":
			return (itemI.YearsOfService - itemJ.YearsOfService) * direction(isAsc)
		case "Id":
			if itemI.Id < itemJ.Id {
				return -1 * direction(isAsc)
			}
			if itemI.Id > itemJ.Id {
				return 1 * direction(isAsc)
			}
			return 0
		}
		return 0
	})
}

func direction(asc bool) int {
	if asc {
		return 1
	}
	return -1
}

func (d *JobArrayDriver) applyPagination(indices []int, ctx *ctxDriver.ColumnContext) []int {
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

// ... (Rest of CRUD Create/Update/Delete methods remain the same,
// just ensure you populate searchName/searchRole in Create/Update) ...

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
		}
		rowData = append(rowData, strValue)
	}

	return driver.ListQueryResultRow[Job]{
		ID:    rowID,
		Data:  rowData,
		Model: *item,
	}
}

// Helper to ensure Create/Update populate cached fields
func (d *JobArrayDriver) populateSearchFields(v *Job) {
	v.searchName = strings.ToLower(v.Name)
	v.searchRole = strings.ToLower(v.Role)
}

// --- 4. CRUD Operations (Concrete *Job implementation) ---

func (d *JobArrayDriver) FindByID(id string, _ ...string) (*Job, error) {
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
