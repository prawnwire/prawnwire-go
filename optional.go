package prawnwire

import (
	"bytes"
	"encoding/json"
	"time"
)

// String returns a pointer to s, for optional fields where an empty string is
// a value of its own.
func String(s string) *string { return &s }

// Int returns a pointer to n, for optional fields where 0 is a value of its
// own, such as a count or an offset.
func Int(n int) *int { return &n }

// Bool returns a pointer to b, for optional fields where false is a value of
// its own, such as a paused flag.
func Bool(b bool) *bool { return &b }

// FormatTime writes t the way the API reads a date or date-time in a filter:
// ISO 8601 in UTC with milliseconds and a trailing Z.
func FormatTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

type optionalState uint8

const (
	stateUnset optionalState = iota
	stateSet
	stateNull
)

// Optional is a request value with three states: not set (the field is left
// out of the request), set to a value, or set to JSON null. The zero value is
// "not set".
type Optional[T any] struct {
	value T
	state optionalState
}

// Some returns an Optional holding value.
func Some[T any](value T) Optional[T] {
	return Optional[T]{value: value, state: stateSet}
}

// Null returns an Optional that is sent as JSON null.
func Null[T any]() Optional[T] {
	return Optional[T]{state: stateNull}
}

// IsSet reports whether the Optional holds a value.
func (o Optional[T]) IsSet() bool { return o.state == stateSet }

// IsNull reports whether the Optional is an explicit null.
func (o Optional[T]) IsNull() bool { return o.state == stateNull }

// Value returns the value and true when the Optional holds one.
func (o Optional[T]) Value() (T, bool) { return o.value, o.state == stateSet }

// MarshalJSON writes the value, or null when there is none.
func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if o.state == stateSet {
		return json.Marshal(o.value)
	}
	return []byte("null"), nil
}

// UnmarshalJSON reads a value or null.
func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*o = Null[T]()
		return nil
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*o = Some(v)
	return nil
}

// wire is a request body or a part of one, in the API's own names.
type wire = map[string]any

// setString adds key when s is not empty.
func setString(m wire, key, s string) {
	if s != "" {
		m[key] = s
	}
}

// setPtr adds key when v is not nil.
func setPtr[T any](m wire, key string, v *T) {
	if v != nil {
		m[key] = *v
	}
}

// setSlice adds key when s is not nil, so that an empty non-nil slice is sent
// as [] and a nil slice is left out.
func setSlice[T any](m wire, key string, s []T) {
	if s != nil {
		m[key] = s
	}
}
