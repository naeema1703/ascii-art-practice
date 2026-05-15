package main

import (
	"reflect"
	"testing"
)

func TestRenderLine(t *testing.T) {
	// mock banner
	banner := map[rune][]string{
		'A': {
			"A1", "A2", "A3", "A4",
			"A5", "A6", "A7", "A8",
		},
		'B': {
			"B1", "B2", "B3", "B4",
			"B5", "B6", "B7", "B8",
		},
	}

	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr bool
	}{
		{
			name:  "single character",
			input: "A",
			want: []string{
				"A1", "A2", "A3", "A4",
				"A5", "A6", "A7", "A8",
			},
			wantErr: false,
		},
		{
			name:  "multiple characters",
			input: "AB",
			want: []string{
				"A1B1",
				"A2B2",
				"A3B3",
				"A4B4",
				"A5B5",
				"A6B6",
				"A7B7",
				"A8B8",
			},
			wantErr: false,
		},
		{
			name:    "unknown character",
			input:   "C",
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RenderLine(tt.input, banner)

			if (err != nil) != tt.wantErr {
				t.Errorf("expected error = %v, got %v", tt.wantErr, err)
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
