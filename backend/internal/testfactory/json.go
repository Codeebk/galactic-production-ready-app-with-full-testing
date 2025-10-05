package testfactory

import (
	"bytes"
	"encoding/json"
	"testing"
)

// MustJSON serializes v to JSON and returns it as a buffer.
// Panics if serialization fails.
func MustJSON(v any) *bytes.Buffer {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return bytes.NewBuffer(data)
}

// DecodeJSON unmarshals JSON bytes into a value of type T.
// Fails the test if unmarshaling fails.
func DecodeJSON[T any](t *testing.T, b []byte) T {
	var value T
	if err := json.Unmarshal(b, &value); err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}
	return value
}