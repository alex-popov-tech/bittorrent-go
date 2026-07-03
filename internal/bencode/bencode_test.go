package bencode

import (
	"reflect"
	"testing"
)

func TestParseSingleValue(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantValue   interface{}
		wantPointer int
	}{
		{
			name:        "string",
			input:       "5:hello",
			wantValue:   "hello",
			wantPointer: 7,
		},
		{
			name:        "string with multi-digit length",
			input:       "10:hello12345",
			wantValue:   "hello12345",
			wantPointer: 13,
		},
		{
			name:        "empty string",
			input:       "0:",
			wantValue:   "",
			wantPointer: 2,
		},
		{
			name:        "positive integer",
			input:       "i52e",
			wantValue:   52,
			wantPointer: 4,
		},
		{
			name:        "negative integer",
			input:       "i-52e",
			wantValue:   -52,
			wantPointer: 5,
		},
		{
			name:        "zero integer",
			input:       "i0e",
			wantValue:   0,
			wantPointer: 3,
		},
		{
			name:        "empty list",
			input:       "le",
			wantValue:   []interface{}{},
			wantPointer: 2,
		},
		{
			name:        "full list",
			input:       "l5:helloi52ee",
			wantValue:   []interface{}{"hello", 52},
			wantPointer: 13,
		},
		{
			name:        "nested list",
			input:       "ll5:helloee",
			wantValue:   []interface{}{[]interface{}{"hello"}},
			wantPointer: 11,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotValue, gotPointer, err := ParseSingleValue(tt.input, 0)
			if err != nil {
				t.Fatalf("ParseSingleValue(%q, 0) returned unexpected error: %v", tt.input, err)
			}
			if !reflect.DeepEqual(gotValue, tt.wantValue) {
				t.Errorf("ParseSingleValue(%q, 0) value = %#v, want %#v", tt.input, gotValue, tt.wantValue)
			}
			if gotPointer != tt.wantPointer {
				t.Errorf("ParseSingleValue(%q, 0) pointer = %d, want %d", tt.input, gotPointer, tt.wantPointer)
			}
		})
	}
}

func TestParseSingleValueErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "unsupported type", input: "d3:foo3:bare"},
		{name: "integer with non-digit body", input: "iabce"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := ParseSingleValue(tt.input, 0); err == nil {
				t.Errorf("ParseSingleValue(%q, 0) expected an error, got nil", tt.input)
			}
		})
	}
}
