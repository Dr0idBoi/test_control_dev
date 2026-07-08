package main

import (
	"testing"
)

func TestGetUTFLength(t *testing.T) {
	type test struct {
		name    string
		input   []byte
		wantLen int
		wantErr error
	}

	tests := []test{
		{name: "empty", input: []byte{}, wantLen: 0, wantErr: nil},
		{name: "valid", input: []byte("hello"), wantLen: 5, wantErr: nil},
		{name: "valid UTF8", input: []byte("Привет"), wantLen: 6, wantErr: nil},
		{name: "inval", input: []byte{0xff}, wantLen: 0, wantErr: ErrInvalidUTF8},
		{name: "inval conti", input: []byte{0x80}, wantLen: 0, wantErr: ErrInvalidUTF8},
		{name: "mix", input: []byte("Hello\xff"), wantLen: 0, wantErr: ErrInvalidUTF8},
	}

	for _, tc := range tests {
		got, err := GetUTFLength(tc.input)
		if got != tc.wantLen {
			t.Errorf("GetUTFLength(%q) length = %d, want %d", tc.input, got, tc.wantLen)
		}
		if err != tc.wantErr {
			t.Errorf("GetUTFLength(%q) err = %v, want %v", tc.input, err, tc.wantLen)
		}
	}
}
