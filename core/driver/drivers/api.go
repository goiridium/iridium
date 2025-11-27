package drivers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/table/column"
)

type ApiQuery[T core.Model] = func(params map[string]string, ctx *context.FilterQueryContext)

type ApiDriver[T core.Model] struct {
	baseURL    string
	httpClient *http.Client
	name       string
}

func NewApiDriver[T core.Model](baseURL string) *ApiDriver[T] {
	return &ApiDriver[T]{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		name:       "api",
	}
}

func (d *ApiDriver[T]) ListQuery(columns collections.OrderedMap[string, column.IColumnConcrete[T]], filters collections.OrderedMap[string, driver.IDriverFilter[T]], ctx *context.ColumnContext) (*driver.ListQueryResult[T], error) {
	// Build query parameters
	params := url.Values{}
	params.Set("page", strconv.Itoa(ctx.TableRequest.Page))
	params.Set("per_page", strconv.Itoa(ctx.TableRequest.PerPage))

	// Apply filters
	apiParams := make(map[string]string)
	for _, filterData := range ctx.TableRequest.Filters {
		if filterData.Value == "" {
			continue
		}
		//f, ok := filters.Get(filterData.Name)
		//if !ok {
		//	continue
		//}

		// Type assert to API filter
		//if apiFilter, ok := f.(driver.IApiFilters[T]); ok {
		//	filterContext := context.FilterQueryContext{
		//		Name:  filterData.Name,
		//		Value: filterData.Value,
		//	}
		//	apiFilter.GetApiQuery()(apiParams, filterContext)
		//}
	}

	// Add api params to URL
	for key, val := range apiParams {
		params.Set(key, val)
	}

	// Apply search
	if ctx.TableRequest.Search != "" {
		params.Set("search", ctx.TableRequest.Search)
	}

	// Apply sorting
	for _, sortData := range ctx.TableRequest.Sort {
		params.Set("sort_by", sortData.Column)
		params.Set("sort_dir", string(sortData.Direction))
	}

	// Make API request
	resp, err := d.httpClient.Get(d.baseURL + "?" + params.Encode())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Parse response
	var result driver.ListQueryResult[T]
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ... implement other IDriver methods ...
