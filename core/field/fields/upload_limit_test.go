package fields

import "testing"

// A field with MaxSizeBytes(100 << 20) showed "Maximum file size is 100 MB" in
// an app whose requests are held to 32 MB, which refused a file of 33 MB. The
// limit shown leaves room in the request for the rest of the form.
func TestUploadLimitIsWhatARequestCarries(t *testing.T) {
	const mb = 1 << 20
	for name, tc := range map[string]struct{ own, request, want int64 }{
		"the field's own":               {5 * mb, 32 * mb, 5 * mb},
		"above a request":               {100 * mb, 32 * mb, 31 * mb},
		"as large as a request":         {32 * mb, 32 * mb, 31 * mb},
		"none of its own":               {0, 32 * mb, 31 * mb},
		"a small request":               {10 * mb, 4 * mb, 3.5 * mb},
		"a small limit":                 {4000, 4 * mb, 4000},
		"no request limit":              {100 * mb, 0, 100 * mb},
		"neither":                       {0, 0, 0},
		"a limit just within a request": {31 * mb, 32 * mb, 31 * mb},
	} {
		if got := UploadLimit(tc.own, tc.request); got != tc.want {
			t.Errorf("%s: UploadLimit(%d, %d) = %d, want %d", name, tc.own, tc.request, got, tc.want)
		}
	}
}
