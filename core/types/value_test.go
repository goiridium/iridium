package types

import (
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/globals"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToStringArr(t *testing.T) {
	testTime := time.Date(2026, time.July, 17, 14, 30, 0, 0, time.UTC)
	integer := int64(42)

	tests := []struct {
		name     string
		convert  func() []string
		expected []string
	}{
		{name: "string", convert: func() []string { return ToStringArr("hello") }, expected: []string{"hello"}},
		{name: "boolean", convert: func() []string { return ToStringArr(true) }, expected: []string{"true"}},
		{name: "integer", convert: func() []string { return ToStringArr(int64(42)) }, expected: []string{"42"}},
		{name: "float", convert: func() []string { return ToStringArr(3.25) }, expected: []string{"3.25"}},
		{name: "time", convert: func() []string { return ToStringArr(testTime) }, expected: []string{testTime.Format(globals.DateTimeLocalMilli)}},
		{name: "integer pointer", convert: func() []string { return ToStringArr(&integer) }, expected: []string{"42"}},
		{name: "nil integer pointer", convert: func() []string { return ToStringArr((*int64)(nil)) }, expected: []string{""}},
		{name: "string slice", convert: func() []string { return ToStringArr([]string{"one", "two"}) }, expected: []string{"one", "two"}},
		{name: "integer slice", convert: func() []string { return ToStringArr([]int64{1, 2}) }, expected: []string{"1", "2"}},
		{name: "nullable integer slice", convert: func() []string { return ToStringArr([]*int64{&integer, nil}) }, expected: []string{"42", ""}},
		{name: "empty slice", convert: func() []string { return ToStringArr([]float64{}) }, expected: []string{}},
		{name: "nil slice", convert: func() []string { return ToStringArr([]bool(nil)) }, expected: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.convert())
		})
	}
}

func TestParseCanonicalStateValues(t *testing.T) {
	t.Run("scalar values", func(t *testing.T) {
		stringValue, err := Parse[string]([]string{"hello"})
		require.NoError(t, err)
		assert.Equal(t, "hello", stringValue)

		boolValue, err := Parse[bool]([]string{"true"})
		require.NoError(t, err)
		assert.True(t, boolValue)

		intValue, err := Parse[int64]([]string{"-42"})
		require.NoError(t, err)
		assert.Equal(t, int64(-42), intValue)

		floatValue, err := Parse[float64]([]string{"3.25"})
		require.NoError(t, err)
		assert.Equal(t, 3.25, floatValue)

		timeValue, err := Parse[time.Time]([]string{"2026-07-17T14:30:00.000"})
		require.NoError(t, err)
		assert.Equal(t, 2026, timeValue.Year())
	})

	t.Run("slice values", func(t *testing.T) {
		strings, err := Parse[[]string]([]string{"one", "two"})
		require.NoError(t, err)
		assert.Equal(t, []string{"one", "two"}, strings)

		booleans, err := Parse[[]bool]([]string{"true", "false"})
		require.NoError(t, err)
		assert.Equal(t, []bool{true, false}, booleans)

		integers, err := Parse[[]int64]([]string{"1", "2"})
		require.NoError(t, err)
		assert.Equal(t, []int64{1, 2}, integers)

		floats, err := Parse[[]float64]([]string{"1.25", "2.5"})
		require.NoError(t, err)
		assert.Equal(t, []float64{1.25, 2.5}, floats)

		times, err := Parse[[]time.Time]([]string{"2026-07-17T14:30:00.000", "2026-07-18T15:45:00.000"})
		require.NoError(t, err)
		require.Len(t, times, 2)
	})

	t.Run("nullable values", func(t *testing.T) {
		integer, err := Parse[*int64]([]string{"42"})
		require.NoError(t, err)
		require.NotNil(t, integer)
		assert.Equal(t, int64(42), *integer)

		integers, err := Parse[[]*int64]([]string{"1", ""})
		require.NoError(t, err)
		require.Len(t, integers, 2)
		require.NotNil(t, integers[0])
		assert.Equal(t, int64(1), *integers[0])
		assert.Nil(t, integers[1])

		text, err := Parse[*string]([]string{"hello"})
		require.NoError(t, err)
		require.NotNil(t, text)
		assert.Equal(t, "hello", *text)

		boolean, err := Parse[*bool]([]string{"true"})
		require.NoError(t, err)
		require.NotNil(t, boolean)
		assert.True(t, *boolean)

		decimal, err := Parse[*float64]([]string{"2.5"})
		require.NoError(t, err)
		require.NotNil(t, decimal)
		assert.Equal(t, 2.5, *decimal)

		date, err := Parse[*time.Time]([]string{"2026-07-17T14:30:00Z"})
		require.NoError(t, err)
		require.NotNil(t, date)

		texts, err := Parse[[]*string]([]string{"hello", ""})
		require.NoError(t, err)
		require.Len(t, texts, 2)
		assert.Nil(t, texts[1])

		booleans, err := Parse[[]*bool]([]string{"true", ""})
		require.NoError(t, err)
		require.Len(t, booleans, 2)
		assert.Nil(t, booleans[1])

		decimals, err := Parse[[]*float64]([]string{"2.5", ""})
		require.NoError(t, err)
		require.Len(t, decimals, 2)
		assert.Nil(t, decimals[1])

		dates, err := Parse[[]*time.Time]([]string{"2026-07-17T14:30:00Z", ""})
		require.NoError(t, err)
		require.Len(t, dates, 2)
		assert.Nil(t, dates[1])
	})
}

func TestParseEmptyState(t *testing.T) {
	t.Run("scalar zero values", func(t *testing.T) {
		text, err := Parse[string]([]string{""})
		require.NoError(t, err)
		assert.Empty(t, text)

		boolean, err := Parse[bool]([]string{""})
		require.NoError(t, err)
		assert.False(t, boolean)

		integer, err := Parse[int64]([]string{""})
		require.NoError(t, err)
		assert.Zero(t, integer)

		decimal, err := Parse[float64]([]string{""})
		require.NoError(t, err)
		assert.Zero(t, decimal)

		date, err := Parse[time.Time]([]string{""})
		require.NoError(t, err)
		assert.True(t, date.IsZero())
	})

	t.Run("nullable scalars become nil", func(t *testing.T) {
		integer, err := Parse[*int64]([]string{""})
		require.NoError(t, err)
		assert.Nil(t, integer)

		decimal, err := Parse[*float64]([]string{""})
		require.NoError(t, err)
		assert.Nil(t, decimal)

		date, err := Parse[*time.Time]([]string{""})
		require.NoError(t, err)
		assert.Nil(t, date)
	})

	t.Run("slices preserve positions", func(t *testing.T) {
		strings, err := Parse[[]string]([]string{"one", ""})
		require.NoError(t, err)
		assert.Equal(t, []string{"one", ""}, strings)

		integers, err := Parse[[]int64]([]string{"1", ""})
		require.NoError(t, err)
		assert.Equal(t, []int64{1, 0}, integers)

		nullableIntegers, err := Parse[[]*int64]([]string{"1", ""})
		require.NoError(t, err)
		require.Len(t, nullableIntegers, 2)
		assert.Nil(t, nullableIntegers[1])
	})
}

func TestParseRejectsInvalidCanonicalValues(t *testing.T) {
	_, err := Parse[int64]([]string{"invalid"})
	require.Error(t, err)

	_, err = Parse[float64]([]string{"invalid"})
	require.Error(t, err)

	_, err = Parse[bool]([]string{"invalid"})
	require.Error(t, err)

	_, err = Parse[time.Time]([]string{"invalid"})
	require.Error(t, err)
}

func TestFlatten(t *testing.T) {
	assert.Equal(t, []any{int64(42)}, Flatten(int64(42)))
	assert.Equal(t, []any{"one", "two"}, Flatten([]string{"one", "two"}))
	assert.Equal(t, []any{}, Flatten([]float64(nil)))
}

func TestCanonicalRoundTrip(t *testing.T) {
	original := []*int64{pointerToInt64(1), nil, pointerToInt64(3)}
	state := ToStringArr(original)
	parsed, err := Parse[[]*int64](state)
	require.NoError(t, err)
	require.Len(t, parsed, len(original))
	assert.Equal(t, *original[0], *parsed[0])
	assert.Nil(t, parsed[1])
	assert.Equal(t, *original[2], *parsed[2])
}

func pointerToInt64(value int64) *int64 { return &value }
