package fields

import (
	"fmt"
	"reflect"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields/config"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/globals"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/types"
	"github.com/goiridium/iridium/internal/registry"
)

var (
	timeType        = reflect.TypeFor[time.Time]()
	timePointerType = reflect.TypeFor[*time.Time]()
)

// TimeResolvable is the date / date-time / range picker, backed by
// flatpickr on the front-end.
type TimeResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	*bfield.TimeBlockResolvable[*ctxform.Field[T]]
}

func NewTime[T core.Model](name string) *TimeResolvable[T] {
	reg[T]()
	dtr := &TimeResolvable[T]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		TimeBlockResolvable:     bfield.NewTimeBlockResolvable[*ctxform.Field[T]](),
	}
	dtr.FieldNode().HoldsTime()
	return dtr
}

// Timezone configures this field with an IANA timezone name. Invalid names are
// developer configuration errors and fail immediately during form setup.
func (i *TimeResolvable[T]) Timezone(name string) *TimeResolvable[T] {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("invalid timezone %q: %v", name, err))
	}
	return i.Location(location)
}

// Location configures this field with any time.Location, including locations
// created with time.FixedZone.
func (i *TimeResolvable[T]) Location(location *time.Location) *TimeResolvable[T] {
	if location == nil {
		panic("time field location cannot be nil")
	}
	tools.SetFieldValue(&i.LocationPtr, location)
	return i
}

func (i *TimeResolvable[T]) LocationFn(fn func(*ctxform.Field[T]) (*time.Location, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.LocationPtr, fn)
	return i
}

func (i *TimeResolvable[T]) resolvedLocation(ctx *ctxform.Field[T]) *time.Location {
	if ctx != nil {
		if location := locationFromStateParameters(ctx.StateCodecParameters()); location != nil {
			return location
		}
	}
	if location := i.LocationPtr.Get(ctx); location != nil {
		return location
	}
	return ctxbase.ConfigFor(ctx).GetLocation()
}

func locationFromStateParameters(parameters map[string]string) *time.Location {
	name := parameters["timezone"]
	if name == "" {
		return nil
	}
	if location, err := time.LoadLocation(name); err == nil {
		return location
	}
	offset, err := strconv.Atoi(parameters["timezone_offset"])
	if err != nil {
		return nil
	}
	return time.FixedZone(name, offset)
}

// StateCodecParameters captures the presentation context needed to interpret
// the previous render's wall-clock value after a request changes the current
// definition or timezone.
func (i *TimeResolvable[T]) StateCodecParameters(ctx *ctxform.Field[T]) map[string]string {
	location := i.LocationPtr.Get(ctx)
	if location == nil {
		location = ctxbase.ConfigFor(ctx).GetLocation()
	}
	if location == nil {
		location = time.UTC
	}
	_, offset := time.Now().In(location).Zone()
	return map[string]string{
		"timezone":        location.String(),
		"timezone_offset": strconv.Itoa(offset),
	}
}

func parseTimeState(value string, location *time.Location) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed.In(location), nil
	}
	return time.ParseInLocation(globals.DateTimeLocalMilli, value, location)
}

// parseClockState reads the value of a time-only field. A clock has no date
// to carry it across zones, so its wall clock is kept exactly as written, on
// 0000-01-01 in UTC (see timeOnlyClock), whatever date the value was written
// with.
func parseClockState(value string, location *time.Location) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	parsed, ok := keptInstant(value)
	if !ok {
		var err error
		if parsed, err = time.ParseInLocation(globals.DateTimeLocalMilli, value, location); err != nil {
			return time.Time{}, err
		}
	}
	return timeOnlyClock(parsed), nil
}

// timeOnlyClock puts the wall clock of t on 0000-01-01 in UTC: time-only
// values are stored with year 0 (on the year-1 date the picker writes, a UTC
// midnight would be the zero time, which reads back as no value), and in UTC
// so that converting one to UTC keeps its clock. In a zone, year 0 is in the
// zone's local mean time, an offset in odd seconds (-5:17:32 in Toronto).
func timeOnlyClock(t time.Time) time.Time {
	return time.Date(0, time.January, 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
}

// pickerClock writes a time-only value as the picker does, on 0001-01-01, so
// the value the page renders is the one the picker would write back.
func pickerClock(t time.Time) string {
	return "0001-01-01T" + t.Format("15:04:05.000")
}

// calendarDate is the date t is written with, in t's own location, at
// midnight UTC: how a date-only field holds a date, so that no zone moves it.
func calendarDate(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// parseDateState reads the value of a date-only field: the date it is
// written with, at midnight UTC. A date has no zone, so the location is not
// used.
func parseDateState(value string, _ *time.Location) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	parsed, ok := keptInstant(value)
	if !ok {
		var err error
		if parsed, err = time.Parse(globals.DateTimeLocalMilli, value); err != nil {
			return time.Time{}, err
		}
	}
	return calendarDate(parsed), nil
}

// modelDate is the date a model's time holds for a date-only field. Midnight
// UTC (how the field saves a date, and how a DATE column reads) is that date.
// Any other time is an instant, whose date is taken in the field's location:
// a date saved at midnight in the field's zone reads back as that date.
func modelDate(t time.Time, location *time.Location) time.Time {
	if isMidnightUTC(t) {
		return calendarDate(t.UTC())
	}
	return calendarDate(t.In(location))
}

func isMidnightUTC(t time.Time) bool {
	utc := t.UTC()
	return utc.Hour() == 0 && utc.Minute() == 0 && utc.Second() == 0 && utc.Nanosecond() == 0
}

// keptLayout writes a kept instant whose zone offset has seconds (local mean
// time), which RFC 3339 can't: its wall clock and instant both stay exact.
const keptLayout = "2006-01-02T15:04:05.999999999Z07:00:00"

// keepInstant writes a stored value that isn't in a date-only or time-only
// field's own form (a date-only field's midnight UTC, a time-only field's
// year 0) into the state as the instant it is, with its own offset, so that
// a save leaving the field alone stores it unchanged. The field shows the
// date or clock it holds; a value the user or the app sets is written in the
// field's own form.
func keepInstant(t time.Time) string {
	if _, offset := t.Zone(); offset%60 != 0 {
		return t.Format(keptLayout)
	}
	return t.Format(time.RFC3339Nano)
}

// keptInstant parses a value written with an offset, in RFC 3339 or, for an
// offset with seconds, in keptLayout: a kept instant, a date-only field's own
// midnight UTC, or a value posted that way. Every parser of a date-only or
// time-only value reads both, so the browser codec and validation agree.
func keptInstant(value string) (time.Time, bool) {
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed, true
	}
	if parsed, err := time.Parse(keptLayout, value); err == nil {
		return parsed, true
	}
	return time.Time{}, false
}

// readDateState reads a date-only field's state: a kept instant is the date
// it falls on in the field's location (as modelDate), anything else the date
// it is written with.
func readDateState(value string, location *time.Location) (time.Time, error) {
	if parsed, ok := keptInstant(value); ok {
		return modelDate(parsed, location), nil
	}
	return parseDateState(value, location)
}

// readClockState reads a time-only field's state: a kept instant gives the
// wall clock it holds in the application's zone, where it was read from the
// model, on 0000-01-01 in UTC.
func readClockState(value string, location *time.Location) (time.Time, error) {
	if parsed, ok := keptInstant(value); ok {
		return timeOnlyClock(parsed), nil
	}
	return parseClockState(value, location)
}

// isDateOnly reports whether the field picks a date with no time of day.
func (i *TimeResolvable[T]) isDateOnly(ctx *ctxform.Field[T]) bool {
	return !i.HasTimeBool.Get(ctx) && !i.HideCalendarBool.Get(ctx)
}

// stateParser picks how this field reads its state: a time-only field keeps
// its wall clock, a date-only field its calendar date, and a date and time
// is an instant.
func (i *TimeResolvable[T]) stateParser(ctx *ctxform.Field[T]) func(string, *time.Location) (time.Time, error) {
	if i.HideCalendarBool.Get(ctx) {
		return readClockState
	}
	if !i.HasTimeBool.Get(ctx) {
		return readDateState
	}
	return parseTimeState
}

// canonicalInstant writes an instant for the form state. RFC 3339 offsets
// have whole minutes, so an instant whose zone offset has seconds (local mean
// time before the zone adopted standard time: Toronto before 1895) is written
// in UTC rather than lose them.
func canonicalInstant(t time.Time) string {
	if _, offset := t.Zone(); offset%60 != 0 {
		t = t.UTC()
	}
	return t.Format(time.RFC3339Nano)
}

func parseModelTimeState(value string, location *time.Location) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed, nil
	}
	return time.ParseInLocation(globals.DateTimeLocalMilli, value, location)
}

func isTimeTarget(target reflect.Type) bool {
	if target == nil {
		return false
	}
	if target == timeType || target == timePointerType {
		return true
	}
	return target.Kind() == reflect.Slice && (target.Elem() == timeType || target.Elem() == timePointerType)
}

func (i *TimeResolvable[T]) SupportsStateType(target reflect.Type) bool {
	return isTimeTarget(target)
}

// TimeStateCodecID names the state codec of a time field.
const TimeStateCodecID = "time"

func (i *TimeResolvable[T]) StateCodecID() string {
	return TimeStateCodecID
}

func (i *TimeResolvable[T]) StateCodecVersion() string {
	return "1"
}

func (i *TimeResolvable[T]) ParseState(state []string, ctx *ctxform.Field[T], target reflect.Type) (any, error) {
	location := i.resolvedLocation(ctx)
	parse := i.stateParser(ctx)
	if target == timeType {
		if len(state) == 0 {
			return time.Time{}, nil
		}
		return parse(state[0], location)
	}
	if target == timePointerType {
		if len(state) == 0 || state[0] == "" {
			return (*time.Time)(nil), nil
		}
		parsed, err := parse(state[0], location)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}

	if target.Elem() == timeType {
		result := make([]time.Time, 0, len(state))
		for _, value := range state {
			parsed, err := parse(value, location)
			if err != nil {
				return nil, err
			}
			result = append(result, parsed)
		}
		return result, nil
	}

	result := make([]*time.Time, 0, len(state))
	for _, value := range state {
		if value == "" {
			result = append(result, nil)
			continue
		}
		parsed, err := parse(value, location)
		if err != nil {
			return nil, err
		}
		result = append(result, &parsed)
	}
	return result, nil
}

func (i *TimeResolvable[T]) SerializeState(value any, ctx *ctxform.Field[T]) ([]string, error) {
	location := i.resolvedLocation(ctx)
	timeOnly := i.HideCalendarBool.Get(ctx)
	dateOnly := i.isDateOnly(ctx)
	format := func(value time.Time) string {
		if value.IsZero() {
			return ""
		}
		if timeOnly {
			return timeOnlyClock(value).Format(globals.DateTimeLocalMilli)
		}
		if dateOnly {
			return calendarDate(value).Format(globals.DateTimeLocalMilli)
		}
		return value.In(location).Format(globals.DateTimeLocalMilli)
	}
	switch typed := value.(type) {
	case time.Time:
		return []string{format(typed)}, nil
	case *time.Time:
		if typed == nil {
			return []string{""}, nil
		}
		return []string{format(*typed)}, nil
	case []time.Time:
		result := make([]string, len(typed))
		for index, item := range typed {
			result[index] = format(item)
		}
		return result, nil
	case []*time.Time:
		result := make([]string, len(typed))
		for index, item := range typed {
			if item != nil {
				result[index] = format(*item)
			}
		}
		return result, nil
	default:
		return nil, fmt.Errorf("time field cannot serialize %T", value)
	}
}

func (i *TimeResolvable[T]) StateFromBrowser(state []string, ctx *ctxform.Field[T]) ([]string, error) {
	location := i.resolvedLocation(ctx)
	timeOnly := i.HideCalendarBool.Get(ctx)
	dateOnly := i.isDateOnly(ctx)
	result := make([]string, len(state))
	for index, value := range state {
		if value == "" {
			continue
		}
		if timeOnly {
			clock, err := parseClockState(value, location)
			if err != nil {
				return nil, err
			}
			result[index] = clock.Format(globals.DateTimeLocalMilli)
			continue
		}
		if dateOnly {
			date, err := parseDateState(value, location)
			if err != nil {
				return nil, err
			}
			result[index] = date.Format(time.RFC3339Nano)
			continue
		}
		parsed, err := parseTimeState(value, location)
		if err != nil {
			return nil, err
		}
		result[index] = canonicalInstant(parsed)
	}
	return result, nil
}

func (i *TimeResolvable[T]) StateFromModel(state []string, ctx *ctxform.Field[T]) ([]string, error) {
	// ParseTypeToValues encodes model times as wall-clock values in the
	// application's configured location. That is different from a browser
	// picker value, whose wall clock belongs to this field's configured zone.
	modelLocation := ctxbase.ConfigFor(ctx).GetLocation()
	timeOnly := i.HideCalendarBool.Get(ctx)
	dateOnly := i.isDateOnly(ctx)
	result := make([]string, len(state))
	for index, value := range state {
		if value == "" {
			continue
		}
		parsed, err := parseModelTimeState(value, modelLocation)
		if err != nil {
			return nil, err
		}
		if timeOnly && parsed.Year() == 0 {
			result[index] = timeOnlyClock(parsed).Format(globals.DateTimeLocalMilli)
			continue
		}
		if dateOnly && isMidnightUTC(parsed) {
			result[index] = calendarDate(parsed.UTC()).Format(time.RFC3339Nano)
			continue
		}
		if timeOnly || dateOnly {
			// Stored with a date or time of day the field doesn't show.
			result[index] = keepInstant(parsed)
			continue
		}
		result[index] = canonicalInstant(parsed)
	}
	return result, nil
}

func (i *TimeResolvable[T]) StateForDisplay(state []string, ctx *ctxform.Field[T]) ([]string, error) {
	location := i.resolvedLocation(ctx)
	timeOnly := i.HideCalendarBool.Get(ctx)
	dateOnly := i.isDateOnly(ctx)
	result := make([]string, len(state))
	for index, value := range state {
		if value == "" {
			continue
		}
		if timeOnly {
			clock, err := readClockState(value, location)
			if err != nil {
				return nil, err
			}
			result[index] = pickerClock(clock)
			continue
		}
		if dateOnly {
			date, err := readDateState(value, location)
			if err != nil {
				return nil, err
			}
			result[index] = date.Format(globals.DateTimeLocalMilli)
			continue
		}
		parsed, err := time.Parse(time.RFC3339Nano, value)
		if err != nil {
			// A bare wall clock in the draft has not been through the browser
			// codec yet (a field default is one): like a browser value, it
			// belongs to this field's zone, not the server's.
			parsed, err = time.ParseInLocation(globals.DateTimeLocalMilli, value, location)
		}
		if err != nil {
			return nil, err
		}
		if parsed.Year() <= 0 {
			result[index] = parsed.Format(globals.DateTimeLocalMilli)
			continue
		}
		result[index] = parsed.In(location).Format(globals.DateTimeLocalMilli)
	}
	return result, nil
}

func (i *TimeResolvable[T]) StateForModel(state []string, ctx *ctxform.Field[T]) ([]string, error) {
	location := i.resolvedLocation(ctx)
	timeOnly := i.HideCalendarBool.Get(ctx)
	dateOnly := i.isDateOnly(ctx)
	result := make([]string, len(state))
	for index, value := range state {
		if dateOnly || timeOnly {
			// A stored value nobody changed is stored again as it was.
			if parsed, ok := keptInstant(value); ok {
				result[index] = canonicalInstant(parsed)
				continue
			}
		}
		if dateOnly {
			// The model gets the date at midnight UTC: no zone moves it.
			date, err := readDateState(value, location)
			if err != nil {
				return nil, err
			}
			if !date.IsZero() {
				result[index] = date.Format(time.RFC3339Nano)
			}
			continue
		}
		if timeOnly {
			// The model gets the clock on 0000-01-01 in UTC, written with
			// its zone so the model decoder doesn't read it in the
			// application's. ParseTypeToValues writes a year-0 time back as a
			// bare wall clock, so the clock survives a save and reload.
			if value == "" {
				continue
			}
			clock, err := parseClockState(value, location)
			if err != nil {
				return nil, err
			}
			result[index] = clock.Format(time.RFC3339Nano)
			continue
		}
		parsed, err := parseTimeState(value, location)
		if err != nil {
			return nil, err
		}
		if !parsed.IsZero() {
			result[index] = canonicalInstant(parsed)
		}
	}
	return result, nil
}

// Single (default) indicates this field will be handling a single date/time field.
func (i *TimeResolvable[T]) Single() *TimeResolvable[T] {
	tools.SetFieldValue(&i.ModeConst, config.ModeSingle)
	if !i.SetMode {
		i.SetMode = true
	} else {
		panic("Cannot set mode more than once")
	}
	return i
}

// Multiple lets the user pick any number of discrete dates. An As callback
// that takes a []time.Time sees every date.
func (i *TimeResolvable[T]) Multiple() *TimeResolvable[T] {
	tools.SetFieldValue(&i.ModeConst, config.ModeMultiple)
	i.FieldNode().HoldsMany()
	if !i.SetMode {
		i.SetMode = true
	} else {
		panic("Cannot set mode more than once")
	}
	return i
}

// Range lets the user pick a contiguous from-to range.
func (i *TimeResolvable[T]) Range() *TimeResolvable[T] {
	tools.SetFieldValue(&i.ModeConst, config.ModeRange)
	i.FieldNode().HoldsMany()
	if !i.SetMode {
		i.SetMode = true
	} else {
		panic("Cannot set mode more than once")
	}
	return i
}

func (i *TimeResolvable[T]) CustomConfig(config map[string]any) *TimeResolvable[T] {
	tools.SetFieldValue(&i.CustomConfigMap, config)
	return i
}

func (i *TimeResolvable[T]) CustomConfigFn(fn func(fieldContext *ctxform.Field[T]) (map[string]any, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.CustomConfigMap, fn)
	return i
}

// DisplayFormat sets the text the box shows, in flatpickr's tokens ("D, M j, Y"). Without one a date is
// 2026-06-15, and a time follows the picker's clock: 2:30 PM, or 14:30 with Time24Hr.
func (i *TimeResolvable[T]) DisplayFormat(format string) *TimeResolvable[T] {
	tools.SetFieldValue(&i.DisplayFormatStr, format)
	return i
}

func (i *TimeResolvable[T]) DisplayFormatFn(fn func(fieldContext *ctxform.Field[T]) (string, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.DisplayFormatStr, fn)
	return i
}

// Time24Hr gives the picker a 24-hour clock, and shows its time as 14:30 in the box instead of 2:30 PM.
func (i *TimeResolvable[T]) Time24Hr(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&i.Time24HrBool, len(on) == 0 || on[0])
	return i
}

func (i *TimeResolvable[T]) Time24HrFn(fn func(fieldContext *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.Time24HrBool, fn)
	return i
}

func (i *TimeResolvable[T]) HideCalendar(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&i.HideCalendarBool, len(on) == 0 || on[0])
	return i
}

func (i *TimeResolvable[T]) HideCalendarFn(fn func(fieldContext *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.HideCalendarBool, fn)
	return i
}

// NativeMobile allows Flatpickr to use the browser's native mobile picker.
func (i *TimeResolvable[T]) NativeMobile(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&i.NativeMobileBool, len(on) == 0 || on[0])
	return i
}

// NativeMobileFn resolves whether the browser's native mobile picker is used.
func (i *TimeResolvable[T]) NativeMobileFn(fn func(fieldContext *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.NativeMobileBool, fn)
	return i
}

func (i *TimeResolvable[T]) HourIncrement(increment uint) *TimeResolvable[T] {
	tools.SetFieldValue(&i.HourIncrementInt, increment)
	return i
}

func (i *TimeResolvable[T]) HourIncrementFn(fn func(fieldContext *ctxform.Field[T]) (uint, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.HourIncrementInt, fn)
	return i
}

func (i *TimeResolvable[T]) MinuteIncrement(increment uint) *TimeResolvable[T] {
	tools.SetFieldValue(&i.MinuteIncrementInt, increment)
	return i
}

func (i *TimeResolvable[T]) MinuteIncrementFn(fn func(fieldContext *ctxform.Field[T]) (uint, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.MinuteIncrementInt, fn)
	return i
}

func (i *TimeResolvable[T]) ShowSeconds(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&i.HasSecondsBool, len(on) == 0 || on[0])
	return i
}

func (i *TimeResolvable[T]) ShowSecondsFn(fn func(fieldContext *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.HasSecondsBool, fn)
	return i
}

func (i *TimeResolvable[T]) WeekNumbers(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&i.WeekNumbersBool, len(on) == 0 || on[0])
	return i
}

func (i *TimeResolvable[T]) WeekNumbersFn(fn func(fieldContext *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.WeekNumbersBool, fn)
	return i
}

func (i *TimeResolvable[T]) ShowTime(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&i.HasTimeBool, len(on) == 0 || on[0])
	return i
}

func (i *TimeResolvable[T]) ShowTimeFn(fn func(fieldContext *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.HasTimeBool, fn)
	return i
}

func (i *TimeResolvable[T]) DefaultHour(hour uint) *TimeResolvable[T] {
	tools.SetFieldValue(&i.DefaultHourInt, hour)
	return i
}

func (i *TimeResolvable[T]) DefaultHourFn(fn func(fieldContext *ctxform.Field[T]) (uint, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.DefaultHourInt, fn)
	return i
}

func (i *TimeResolvable[T]) DefaultMinute(minute uint) *TimeResolvable[T] {
	tools.SetFieldValue(&i.DefaultMinuteInt, minute)
	return i
}

func (i *TimeResolvable[T]) DefaultMinuteFn(fn func(fieldContext *ctxform.Field[T]) (uint, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.DefaultMinuteInt, fn)
	return i
}

// AllowInput lets the user type into the box, as the field displays its dates. Text that isn't a date the field takes
// stays in the box, with a message that says what is wrong, and the form isn't saved until the user corrects it or
// empties the box. ValidationMessages can word that message, under "validation.datetime".
func (i *TimeResolvable[T]) AllowInput(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&i.AllowInputBool, len(on) == 0 || on[0])
	return i
}

func (i *TimeResolvable[T]) AllowInputFn(fn func(fieldContext *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.AllowInputBool, fn)
	return i
}

func (i *TimeResolvable[T]) MaxDate(date time.Time) *TimeResolvable[T] {
	tools.SetFieldValue(&i.MaxDateT, &date)
	return i
}

func (i *TimeResolvable[T]) MaxDateFn(fn func(fieldContext *ctxform.Field[T]) (*time.Time, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.MaxDateT, fn)
	return i
}

func (i *TimeResolvable[T]) MinDate(date time.Time) *TimeResolvable[T] {
	tools.SetFieldValue(&i.MinDateT, &date)
	return i
}

func (i *TimeResolvable[T]) MinDateFn(fn func(fieldContext *ctxform.Field[T]) (*time.Time, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.MinDateT, fn)
	return i
}

func (i *TimeResolvable[T]) WhitelistDates(dates ...time.Time) *TimeResolvable[T] {
	tools.SetFieldValue(&i.WhitelistDatesT, dates)
	return i
}

func (i *TimeResolvable[T]) WhitelistDatesFn(fn func(fieldContext *ctxform.Field[T]) ([]time.Time, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.WhitelistDatesT, fn)
	return i
}

func (i *TimeResolvable[T]) PrefixIcon(icon *icon.Icon) *TimeResolvable[T] {
	tools.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *TimeResolvable[T]) PrefixIconFn(fn func(fieldContext *ctxform.Field[T]) (*icon.Icon, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.PrefixIconObj, fn)
	return i
}

func (i *TimeResolvable[T]) PostfixIcon(icon *icon.Icon) *TimeResolvable[T] {
	tools.SetFieldValue(&i.PostfixIconObj, icon)
	return i
}

func (i *TimeResolvable[T]) PostfixIconFn(fn func(fieldContext *ctxform.Field[T]) (*icon.Icon, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.PostfixIconObj, fn)
	return i
}

// Other
func (i *TimeResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	return registry.MustResolveConcreteWithContext[*TimeResolvable[T], *TimeConcrete, *ctxform.Field[T]](
		ctx, resolvers.TimeResolver, i,
	)
}

func (i *TimeResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return cloneTimeResolvable[T](i)
}

func cloneTimeResolvable[T core.Model](i *TimeResolvable[T]) *TimeResolvable[T] {
	return &TimeResolvable[T]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		TimeBlockResolvable:     i.TimeBlockResolvable.Clone(),
	}
}

// CheckValueState returns an error when state can't be read as a time, or,
// on a Multiple or Range field, as a list of times; ctx.Set refuses such a
// value.
func (i *TimeResolvable[T]) CheckValueState(state []string, ctx *ctxform.Field[T]) error {
	if i.ModeConst.Get(ctx) == config.ModeSingle {
		_, err := ctxform.ParseState[time.Time](ctx, state)
		return err
	}
	_, err := ctxform.ParseState[[]time.Time](ctx, state)
	return err
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

func (r *TimeResolvable[T]) Relationship(relation field.Relationship) *TimeResolvable[T] {
	r.RelationshipObj = relation
	return r
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *TimeResolvable[T]) Live(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, len(on) == 0 || on[0])
	return r
}

// LiveFn is a callback wrapper for Live
func (r *TimeResolvable[T]) LiveFn(value func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// LiveOnBlur makes this field live, as Live does, but a text field sends its change once, when the user leaves it,
// instead of while they type. A toggle, select or picker sends each change as it is made either way.
// LiveOnBlur(false) makes the field not live, as LiveOnBlurFn does when it returns false.
func (r *TimeResolvable[T]) LiveOnBlur(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, len(on) == 0 || on[0])
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, len(on) == 0 || on[0])
	return r
}

// LiveOnBlurFn is a callback wrapper for LiveOnBlur: the field is live on blur when it returns true, and not live
// otherwise.
func (r *TimeResolvable[T]) LiveOnBlurFn(value func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, value)
	return r
}

// Broadcast emits client-side field-change events for this field.
func (r *TimeResolvable[T]) Broadcast(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&r.BroadcastBool, len(on) == 0 || on[0])
	return r
}

// BroadcastFn is a callback wrapper for Broadcast.
func (r *TimeResolvable[T]) BroadcastFn(value func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.BroadcastBool, value)
	return r
}

// Debounce waits d after the last change before a Live field sends it, so a text field doesn't send a request
// per keystroke.
func (r *TimeResolvable[T]) Debounce(d time.Duration) *TimeResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, uint(max(tools.Milliseconds(d), 0)))
	return r
}

// DebounceFn is a callback wrapper for Debounce
func (r *TimeResolvable[T]) DebounceFn(fn func(ctx *ctxform.Field[T]) (time.Duration, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, func(ctx *ctxform.Field[T]) (uint, error) {
		d, err := fn(ctx)
		return uint(max(tools.Milliseconds(d), 0)), err
	})
	return r
}

// Label sets the field's label. Without one, the label is the field's name in
// words: "First name" for FirstName, "City" for Address.City.
func (r *TimeResolvable[T]) Label(label string) *TimeResolvable[T] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *TimeResolvable[T]) LabelFn(label func(ctx *ctxform.Field[T]) (string, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// Tooltip is a method to set the tooltip for a particular field
func (r *TimeResolvable[T]) Tooltip(tip string) *TimeResolvable[T] {
	tools.SetFieldValue(&r.TooltipStr, tip)
	return r
}

// TooltipFn is a callback alias for Tooltip
func (r *TimeResolvable[T]) TooltipFn(fn func(ctx *ctxform.Field[T]) (string, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.TooltipStr, fn)
	return r
}

// Description is a method to set the description for a particular field
func (r *TimeResolvable[T]) Description(description string) *TimeResolvable[T] {
	tools.SetFieldValue(&r.DescriptionStr, description)
	return r
}

// DescriptionFn is a callback alias for Description
func (r *TimeResolvable[T]) DescriptionFn(fn func(ctx *ctxform.Field[T]) (string, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.DescriptionStr, fn)
	return r
}

// HideRequired hides the required indicator without changing validation.
func (r *TimeResolvable[T]) HideRequired(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&r.HideRequiredBool, len(on) == 0 || on[0])
	return r
}

// HideRequiredFn is a callback wrapper for HideRequired.
func (r *TimeResolvable[T]) HideRequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.HideRequiredBool, fn)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *TimeResolvable[T]) DefaultValue(value time.Time) *TimeResolvable[T] {
	field.NoteStateType[T, time.Time](r.FieldNode(), "DefaultValue")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(func(ctx *ctxform.Field[T]) (time.Time, error) {
		return value, nil
	}))
	return r
}

// DefaultValueAs is DefaultValue for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *TimeResolvable[T]) DefaultValueAs[S types.Value](value S) *TimeResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "DefaultValueAs")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(func(ctx *ctxform.Field[T]) (S, error) {
		return value, nil
	}))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *TimeResolvable[T]) DefaultValueFn(fn func(ctx *ctxform.Field[T]) (time.Time, error)) *TimeResolvable[T] {
	field.NoteStateType[T, time.Time](r.FieldNode(), "DefaultValueFn")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(fn))
	return r
}

// DefaultValueFnAs is DefaultValueFn for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *TimeResolvable[T]) DefaultValueFnAs[S types.Value](fn func(ctx *ctxform.Field[T]) (S, error)) *TimeResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "DefaultValueFnAs")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (r *TimeResolvable[T]) Disabled(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&r.DisabledBool, len(on) == 0 || on[0])
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *TimeResolvable[T]) DisabledFn(value func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (r *TimeResolvable[T]) ReadOnly(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&r.ReadOnlyBool, len(on) == 0 || on[0])
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *TimeResolvable[T]) ReadOnlyFn(value func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model. Its rules still run while it is read-only, since that
// value is saved.
func (r *TimeResolvable[T]) Dehydrated(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&r.DehydratedBool, len(on) == 0 || on[0])
	return r
}

// DehydratedFn is a callback wrapper for Dehydrated.
func (r *TimeResolvable[T]) DehydratedFn(value func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.DehydratedBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *TimeResolvable[T]) ColumnSpanFixed(spans int) *TimeResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldutil.ColumnSpanFixed(spans))
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *TimeResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxform.Field[T]) (int, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&i.ColumnSpanMap, tools.MapFn(spans, fieldutil.ColumnSpanFixed))
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *TimeResolvable[T]) ColumnSpan(spans map[string]int) *TimeResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *TimeResolvable[T]) ColumnSpanFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *TimeResolvable[T]) ColumnSpanFull(on ...bool) *TimeResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&r.ColumnSpanMap, map[string]int(nil))
		return r
	}
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// ColumnSpanFullFn is a callback wrapper for ColumnSpanFull: the field spans the whole grid when it returns true, and
// one column otherwise.
func (r *TimeResolvable[T]) ColumnSpanFullFn(full func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldutil.ColumnSpanFullWhen(full))
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element. On a Live
// field they win over the live attributes Iridium adds (hx-trigger, say), so you can change how it refreshes. A
// class joins the element's own classes.
func (r *TimeResolvable[T]) Attributes(attributes templ.Attributes) *TimeResolvable[T] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *TimeResolvable[T]) AttributesFn(attributes func(ctx *ctxform.Field[T]) (templ.Attributes, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// FormatStateUsing formats this field's rendered state each time it resolves.
// It is presentation-only and does not mutate the form's submitted data.
func (r *TimeResolvable[T]) FormatStateUsing(fn func(state time.Time, ctx *ctxform.Field[T]) (time.Time, error)) *TimeResolvable[T] {
	field.NoteStateType[T, time.Time](r.FieldNode(), "FormatStateUsing")
	r.FormatStateUsingFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// FormatStateUsingAs is FormatStateUsing for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *TimeResolvable[T]) FormatStateUsingAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *TimeResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "FormatStateUsingAs")
	r.FormatStateUsingFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeFill allows you to modify the field's state on initial form load.
func (r *TimeResolvable[T]) MutateStateBeforeFill(fn func(state time.Time, ctx *ctxform.Field[T]) (time.Time, error)) *TimeResolvable[T] {
	field.NoteStateType[T, time.Time](r.FieldNode(), "MutateStateBeforeFill")
	r.MutateStateBeforeFillFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeFillAs is MutateStateBeforeFill for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *TimeResolvable[T]) MutateStateBeforeFillAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *TimeResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "MutateStateBeforeFillAs")
	r.MutateStateBeforeFillFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidation allows you to modify the field's state prior to running validation Rules.
func (r *TimeResolvable[T]) MutateStateBeforeValidation(fn func(state time.Time, ctx *ctxform.Field[T]) (time.Time, error)) *TimeResolvable[T] {
	field.NoteStateType[T, time.Time](r.FieldNode(), "MutateStateBeforeValidation")
	r.MutateStateBeforeValidateFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidationAs is MutateStateBeforeValidation for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *TimeResolvable[T]) MutateStateBeforeValidationAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *TimeResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "MutateStateBeforeValidationAs")
	r.MutateStateBeforeValidateFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field 'Set'
// method will run the updated fields AfterStateUpdated callback, but not its rules: they run when the form is
// validated.
func (r *TimeResolvable[T]) AfterStateUpdated(fn func(state time.Time, ctx *ctxform.Field[T]) (time.Time, error)) *TimeResolvable[T] {
	field.NoteStateType[T, time.Time](r.FieldNode(), "AfterStateUpdated")
	r.AfterStateUpdatedFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdatedAs is AfterStateUpdated for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *TimeResolvable[T]) AfterStateUpdatedAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *TimeResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "AfterStateUpdatedAs")
	r.AfterStateUpdatedFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// ValidationMessages words this field's validation messages itself. Each key is the catalogue key of the message it
// replaces ("validation.required", "validation.max_length", ...: the keys of translations.En), and each message may
// use the rule's arguments as the catalogue's does (%d, %s, or {0}, {1}), or leave them out. Keys it doesn't list, and
// empty messages, keep the catalogue's wording, and a custom rule's message is its own unless the rule builds it with
// rules.Message. Calling it again replaces the map. With config.TranslateText on, the messages are translated as
// labels are.
//
//	fields.NewInput[Product]("SKU").Required().MaxLength(12).ValidationMessages(map[string]string{
//		"validation.required":   "Every product needs a SKU",
//		"validation.max_length": "A SKU has at most %d characters",
//	})
func (r *TimeResolvable[T]) ValidationMessages(messages map[string]string) *TimeResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.ValidationMessagesMap, messages)
	return r
}

// ValidationMessagesFn is a callback wrapper for ValidationMessages. Its messages are used as they are: translate them
// with i18n.Text if they need it.
func (r *TimeResolvable[T]) ValidationMessagesFn(messages func(ctx *ctxform.Field[T]) (map[string]string, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.ValidationMessagesMap, messages)
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *TimeResolvable[T]) Inline(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&ir.InlineBool, len(on) == 0 || on[0])
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *TimeResolvable[T]) InlineFn(value func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (ir *TimeResolvable[T]) Hidden(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) == 0 || on[0])
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *TimeResolvable[T]) HiddenFn(value func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (ir *TimeResolvable[T]) Visible(on ...bool) *TimeResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) > 0 && !on[0])
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *TimeResolvable[T]) VisibleFn(value func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, tools.NotFn(value))
	return ir
}

// ExactLength fails if any non-empty value is not exactly length runes.
func (ir *TimeResolvable[T]) ExactLength(length int) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// ExactLengthFn is the dynamic variant of ExactLength; resolves the required length per request.
func (ir *TimeResolvable[T]) ExactLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int]("ExactLengthFn", fn)))
	return ir
}

// In fails if any non-empty value is not in the allowed set.
func (ir *TimeResolvable[T]) In(allowed ...string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// InFn is the dynamic variant of In; resolves the allowed set and run flag per request.
func (ir *TimeResolvable[T]) InFn(fn func(ctx *ctxform.Field[T]) (allowed []string, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string]("InFn", fn)))
	return ir
}

// Is fails if the submitted values differ from expected — useful for asserting a readonly field was not tampered with.
func (ir *TimeResolvable[T]) Is(expected []string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Is(expected))
	return ir
}

// IsFn is the dynamic variant of Is; resolves the expected values per request.
func (ir *TimeResolvable[T]) IsFn(fn func(ctx *ctxform.Field[T]) (expected []string, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string]("IsFn", fn)))
	return ir
}

// LengthBetween fails if any non-empty value's rune count is outside [min, max].
func (ir *TimeResolvable[T]) LengthBetween(min, max int) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

// LengthBetweenFn is the dynamic variant of LengthBetween; resolves min and max per request.
func (ir *TimeResolvable[T]) LengthBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max int, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int]("LengthBetweenFn", fn)))
	return ir
}

// MaxLength fails if any non-empty value exceeds length runes.
func (ir *TimeResolvable[T]) MaxLength(length int) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLength(length))
	return ir
}

// MaxLengthFn is the dynamic variant of MaxLength; resolves the limit per request.
func (ir *TimeResolvable[T]) MaxLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLengthFn(field.AdaptRuleArgs2[T, int]("MaxLengthFn", fn)))
	return ir
}

// MinLength fails if any non-empty value is shorter than length runes.
func (ir *TimeResolvable[T]) MinLength(length int) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLength(length))
	return ir
}

// MinLengthFn is the dynamic variant of MinLength; resolves the minimum per request.
func (ir *TimeResolvable[T]) MinLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLengthFn(field.AdaptRuleArgs2[T, int]("MinLengthFn", fn)))
	return ir
}

// NoImplicitRules disables the validation rules this field adds on its own
// (its type's, such as an email input's, and those of limits such as
// MaxLength), wherever it is called in the chain.
func (ir *TimeResolvable[T]) NoImplicitRules(on ...bool) *TimeResolvable[T] {
	ir.ImplicitRulesBool = len(on) > 0 && !on[0]
	return ir
}

// NotIn fails if any non-empty value appears in the disallowed set.
func (ir *TimeResolvable[T]) NotIn(disallowed ...string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

// NotInFn is the dynamic variant of NotIn; resolves the disallowed set and run flag per request.
func (ir *TimeResolvable[T]) NotInFn(fn func(ctx *ctxform.Field[T]) (disallowed []string, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string]("NotInFn", fn)))
	return ir
}

// Prohibited fails if any non-empty value is submitted for this field.
func (r *TimeResolvable[T]) Prohibited() *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func (r *TimeResolvable[T]) ProhibitedFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("ProhibitedFn", fn), rules.Prohibited()))
	return r
}

// Prohibits fails if this field has a value and the named other field also has a value.
func (r *TimeResolvable[T]) Prohibits(other string) *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func (r *TimeResolvable[T]) ProhibitsFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string]("ProhibitsFn", fn)))
	return r
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label. Required(false) leaves the
// field optional, dropping the rule an earlier Required added.
func (r *TimeResolvable[T]) Required(on ...bool) *TimeResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&r.RequiredBool, false)
		r.ValidationRulesArr = rules.WithoutRequired(r.ValidationRulesArr)
		return r
	}
	tools.SetFieldValue(&r.RequiredBool, true)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

// RequiredFn conditionally marks the field required based on the callback's return value.
// Drives both the asterisk indicator and the validation rule per request.
func (r *TimeResolvable[T]) RequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *TimeResolvable[T] {
	tools.SetFieldValue(&r.RequiredBool, fn)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("RequiredFn", fn), rules.Required()))
	return r
}

// Rules adds validation rules to run against this field's value, after the
// rules set so far (Required, Email, earlier Rules calls, ...).
func (r *TimeResolvable[T]) Rules(fns ...*rules.Rule) *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, fns...)
	return r
}

// RulesFn adds rules computed for each request, run alongside the field's other rules (Required, Rules, ...); it replaces none of them. The dynamic counterpart of Rules(...).
func (r *TimeResolvable[T]) RulesFn(fn func(ctx *ctxform.Field[T]) ([]*rules.Rule, error)) *TimeResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule]("RulesFn", fn)))
	return r
}

// Same fails if this field's values do not exactly match the values of the named other field.
func (ir *TimeResolvable[T]) Same(other string) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func (ir *TimeResolvable[T]) SameFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string]("SameFn", fn)))
	return ir
}

// ValidateFn adds a custom validator to this field. The text of the error it
// returns is shown to the user under the field, as it is, so log an internal
// failure and return rules.NewValidationError with a message written for the
// user.
func (ir *TimeResolvable[T]) ValidateFn(fn rules.CustomValidationCallback[T]) *TimeResolvable[T] {
	ir.CustomValidationRulesArr = append(ir.CustomValidationRulesArr, rules.Custom[T](fn))
	return ir
}

// DateAfter fails if any non-empty datetime value is not strictly after min.
func (ir *TimeResolvable[T]) DateAfter(min time.Time) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfter(min))
	return ir
}

// DateAfterFn is the dynamic variant of DateAfter; resolves the minimum time per request.
func (ir *TimeResolvable[T]) DateAfterFn(fn func(ctx *ctxform.Field[T]) (min time.Time, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfterFn(field.AdaptRuleArgs2[T, time.Time]("DateAfterFn", fn)))
	return ir
}

// DateAfterOrEqual fails if any non-empty datetime value is before min.
func (ir *TimeResolvable[T]) DateAfterOrEqual(min time.Time) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfterOrEqual(min))
	return ir
}

// DateAfterOrEqualFn is the dynamic variant of DateAfterOrEqual; resolves the minimum time per request.
func (ir *TimeResolvable[T]) DateAfterOrEqualFn(fn func(ctx *ctxform.Field[T]) (min time.Time, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeAfterOrEqualFn(field.AdaptRuleArgs2[T, time.Time]("DateAfterOrEqualFn", fn)))
	return ir
}

// DateBefore fails if any non-empty datetime value is not strictly before max.
func (ir *TimeResolvable[T]) DateBefore(max time.Time) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBefore(max))
	return ir
}

// DateBeforeFn is the dynamic variant of DateBefore; resolves the maximum time per request.
func (ir *TimeResolvable[T]) DateBeforeFn(fn func(ctx *ctxform.Field[T]) (max time.Time, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBeforeFn(field.AdaptRuleArgs2[T, time.Time]("DateBeforeFn", fn)))
	return ir
}

// DateBeforeOrEqual fails if any non-empty datetime value is after max.
func (ir *TimeResolvable[T]) DateBeforeOrEqual(max time.Time) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBeforeOrEqual(max))
	return ir
}

// DateBeforeOrEqualFn is the dynamic variant of DateBeforeOrEqual; resolves the maximum time per request.
func (ir *TimeResolvable[T]) DateBeforeOrEqualFn(fn func(ctx *ctxform.Field[T]) (max time.Time, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeBeforeOrEqualFn(field.AdaptRuleArgs2[T, time.Time]("DateBeforeOrEqualFn", fn)))
	return ir
}

// DateEquals fails if any non-empty datetime value does not equal the exact time.
func (ir *TimeResolvable[T]) DateEquals(exact time.Time) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeEquals(exact))
	return ir
}

// DateEqualsFn is the dynamic variant of DateEquals; resolves the exact time per request.
func (ir *TimeResolvable[T]) DateEqualsFn(fn func(ctx *ctxform.Field[T]) (exact time.Time, run bool, err error)) *TimeResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.TimeEqualsFn(field.AdaptRuleArgs2[T, time.Time]("DateEqualsFn", fn)))
	return ir
}

// END GENERATED METHODS
