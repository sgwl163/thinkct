package sys

import (
	"testing"
)

func TestGenerationConfigIDs(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input any
		want  int
	}{
		{"single", 31, 1},
		{"batch", []any{float64(31), float64(32)}, 2},
		{"duplicate", []int64{31, 31}, 1},
		{"empty", []int64{}, 0},
		{"missing", nil, 0},
		{"zero", []int64{31, 0}, 0},
		{"fraction", []any{2.5}, 0},
		{"invalid", "other", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ids, err := generationConfigIDs(tc.input)
			if len(ids) != tc.want || (err != nil) != (tc.want == 0) {
				t.Fatalf("IDs %v, error %v", ids, err)
			}
		})
	}
}
