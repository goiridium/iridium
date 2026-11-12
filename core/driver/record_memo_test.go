package driver_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
)

type memoRoom struct {
	ID   string
	Name string
}

// countingDriver counts the lookups that reach the driver.
type countingDriver struct {
	*slicedriver.SliceDriver[memoRoom]
	lookups *int
}

func (d countingDriver) FindByID(ctx context.Context, id string, relationships ...string) (*memoRoom, error) {
	*d.lookups++
	return d.SliceDriver.FindByID(ctx, id, relationships...)
}

func memoRequest(method string, memo bool) *http.Request {
	r := httptest.NewRequest(method, "/rooms/1", nil)
	r.SetPathValue("room", "1")
	if memo {
		r = r.WithContext(driver.WithRecordMemo(r.Context()))
	}
	return r
}

func newCountingDriver() (countingDriver, *int) {
	rooms := []memoRoom{{ID: "1", Name: "Blue"}}
	lookups := 0
	return countingDriver{SliceDriver: slicedriver.NewSliceDriver(&rooms, nil), lookups: &lookups}, &lookups
}

// A record page looked its record up for the page and again for its form:
// the same query twice in one request.
func TestARequestLooksItsRecordUpOnce(t *testing.T) {
	d, lookups := newCountingDriver()
	r := memoRequest(http.MethodGet, true)

	first, _, err := driver.GetModelFromRequest[memoRoom](r, "room", d)
	if err != nil {
		t.Fatal(err)
	}
	first.Name = "changed by the first caller"
	second, _, err := driver.GetModelFromRequest[memoRoom](r, "room", d)
	if err != nil {
		t.Fatal(err)
	}
	if *lookups != 1 {
		t.Fatalf("the driver was asked %d times in one request, want 1", *lookups)
	}
	if second == first {
		t.Fatal("both callers were handed the same record")
	}
	if second.Name != "Blue" {
		t.Fatalf("the second caller's record is %q: it saw the first caller's change", second.Name)
	}
}

func TestTheRecordMemoAsksAgainWhenTheLookupDiffers(t *testing.T) {
	cases := []struct {
		name   string
		second func(r *http.Request, d countingDriver) (*http.Request, countingDriver, []string)
		first  *http.Request
	}{
		{name: "another request", first: memoRequest(http.MethodGet, true),
			second: func(_ *http.Request, d countingDriver) (*http.Request, countingDriver, []string) {
				return memoRequest(http.MethodGet, true), d, nil
			}},
		{name: "a request that writes", first: memoRequest(http.MethodPost, true),
			second: func(r *http.Request, d countingDriver) (*http.Request, countingDriver, []string) {
				return r, d, nil
			}},
		{name: "no memo in the context", first: memoRequest(http.MethodGet, false),
			second: func(r *http.Request, d countingDriver) (*http.Request, countingDriver, []string) {
				return r, d, nil
			}},
		{name: "other relationships", first: memoRequest(http.MethodGet, true),
			second: func(r *http.Request, d countingDriver) (*http.Request, countingDriver, []string) {
				return r, d, []string{"Owner"}
			}},
		{name: "another driver", first: memoRequest(http.MethodGet, true),
			second: func(r *http.Request, d countingDriver) (*http.Request, countingDriver, []string) {
				rooms := []memoRoom{{ID: "1", Name: "Other scope"}}
				return r, countingDriver{SliceDriver: slicedriver.NewSliceDriver(&rooms, nil), lookups: d.lookups}, nil
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, lookups := newCountingDriver()
			if _, _, err := driver.GetModelFromRequest[memoRoom](tc.first, "room", d); err != nil {
				t.Fatal(err)
			}
			r, second, relationships := tc.second(tc.first, d)
			if _, _, err := driver.GetModelFromRequest[memoRoom](r, "room", second, relationships...); err != nil {
				t.Fatal(err)
			}
			if *lookups != 2 {
				t.Fatalf("the driver was asked %d times, want 2", *lookups)
			}
		})
	}
}
