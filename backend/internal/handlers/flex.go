package handlers

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
)

// flexUint accepts a JSON number, a numeric string, "" or null (form values arrive in all of these shapes).
type flexUint struct{ Value *uint }

// UnmarshalJSON implements json.Unmarshaler.
func (f *flexUint) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(bytes.TrimSpace(b)), `"`)
	if s == "" || s == "null" {
		f.Value = nil
		return nil
	}

	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return &json.UnmarshalTypeError{Value: "string", Type: reflect.TypeFor[uint]()}
	}
	v := uint(n)
	f.Value = &v

	return nil
}

// flexInt accepts a JSON number, a numeric string, "" or null.
type flexInt struct{ Value *int }

// UnmarshalJSON implements json.Unmarshaler.
func (f *flexInt) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(bytes.TrimSpace(b)), `"`)
	if s == "" || s == "null" {
		f.Value = nil
		return nil
	}

	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return &json.UnmarshalTypeError{Value: "string", Type: reflect.TypeFor[int]()}
	}
	v := int(n)
	f.Value = &v

	return nil
}

// flexBool accepts true/false, 1/0, "1"/"0", "true"/"false", or null.
type flexBool struct{ Value *bool }

// UnmarshalJSON implements json.Unmarshaler.
func (f *flexBool) UnmarshalJSON(b []byte) error {
	s := strings.ToLower(strings.Trim(string(bytes.TrimSpace(b)), `"`))
	if s == "null" {
		f.Value = nil
		return nil
	}

	v := s == "true" || s == "1" || s == "on" || s == "yes"
	f.Value = &v

	return nil
}

type flexString struct{ Value *string }

func (f *flexString) UnmarshalJSON(b []byte) error {
	trimmed := bytes.TrimSpace(b)
	if string(trimmed) == "null" {
		f.Value = nil
		return nil
	}

	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		s = string(trimmed)
	}
	f.Value = &s

	return nil
}
