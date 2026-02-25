package rules

import "testing"

func TestGetDecimalPlaces(t *testing.T) {
	tt := map[int]float64{
		1: 23.1,
		3: 3.001,
		0: 23,
		5: 0.00001,
	}
	for expected, flt := range tt {
		places := GetDecimalPlaces(flt)
		if expected != places {
			t.Fatalf("expected %d, got %d", expected, places)
		}
	}
}
