package admin

import (
	"reflect"
	"testing"
)

func TestMenuDeleteIDs(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   any
		want    []int64
		wantErr bool
	}{
		{"single", int64(12), []int64{12}, false},
		{"string single", "12", []int64{12}, false},
		{"batch with string id", []any{"12", int64(13)}, []int64{12, 13}, false},
		{"batch", []int64{12, 13}, []int64{12, 13}, false},
		{"duplicate", []int{12, 12, 13}, []int64{12, 13}, false},
		{"empty", []int64{}, nil, true},
		{"nil", nil, nil, true},
		{"zero", []int64{12, 0}, nil, true},
		{"negative", int64(-1), nil, true},
		{"fraction", 2.5, nil, true},
		{"string", "12x", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := menuDeleteIDs(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("menuDeleteIDs(%v) error = %v, wantErr %v", tc.input, err, tc.wantErr)
			}
			if !tc.wantErr && !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("menuDeleteIDs(%v) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}
