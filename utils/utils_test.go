package utils

import (
	"reflect"
	"testing"
)

func TestGetArraysIntersection(t *testing.T) {
	type args struct {
		a []int64
		b []int64
	}
	tests := []struct {
		name string
		args args
		want []int64
	}{
		{
			name: "some elements common",
			args: args{
				a: []int64{1, 2, 3, 4},
				b: []int64{4, 1, 6, 7},
			},
			want: []int64{4, 1},
		},
		{
			name: "all elements common",
			args: args{
				a: []int64{1, 2, 3, 4},
				b: []int64{1, 2, 3, 4},
			},
			want: []int64{1, 2, 3, 4},
		},
		{
			name: "no common elements",
			args: args{
				a: []int64{1, 2, 3, 4},
				b: []int64{5, 6, 7, 8},
			},
			want: []int64{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetArraysIntersection(tt.args.a, tt.args.b); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetArraysIntersection() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInterfaceToString(t *testing.T) {
	type args struct {
		val interface{}
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name:    "string",
			args:    args{"I'm a string"},
			want:    "I'm a string",
			wantErr: false,
		},
		//any JSON numbers are read as floats anyway
		{
			name:    "float64 but int",
			args:    args{float64(1234)},
			want:    "1234",
			wantErr: false,
		},
		{
			name:    "really float64",
			args:    args{1234.56},
			want:    "1235",
			wantErr: false,
		},
		{
			name:    "bool",
			args:    args{true},
			want:    "true",
			wantErr: false,
		},
		{
			name:    "null",
			args:    args{},
			want:    "null",
			wantErr: false,
		},
		{
			name:    "error",
			args:    args{[]int64{0, 0, 0}},
			want:    "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := InterfaceToString(tt.args.val)
			if (err != nil) != tt.wantErr {
				t.Errorf("InterfaceToString() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("InterfaceToString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterMap(t *testing.T) {
	type args struct {
		entry   map[string]interface{}
		filters map[string]interface{}
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "normal equal compare",
			args: args{
				entry: map[string]interface{}{
					"field1": "text about something",
					"field2": float64(1234),
					"field3": "different text about something",
				},
				filters: map[string]interface{}{
					"field1": "text about something",
					"field2": float64(1234),
				},
			},
			want: true,
		},
		{
			name: "normal not equal compare",
			args: args{
				entry: map[string]interface{}{
					"field1": "text about something",
					"field2": float64(1234),
					"field3": "different text about something",
				},
				filters: map[string]interface{}{
					"field1": "wrong text",
				},
			},
			want: false,
		},
		{
			name: "non existing field filtered",
			args: args{
				entry: map[string]interface{}{
					"field1": "text about something",
					"field2": float64(1234),
					"field3": "different text about something",
				},
				filters: map[string]interface{}{
					"field5": "something",
				},
			},
			want: false,
		},
		{
			name: "other compare options",
			args: args{
				entry: map[string]interface{}{
					"field1": "text about something",
					"field2": float64(1234),
					"field3": "different text about something",
				},
				filters: map[string]interface{}{
					"field1": map[string]interface{}{
						"value": "about",
						"sign":  "%=%",
					},
				},
			},
			want: true,
		},
		{
			name: "some more compare options",
			args: args{
				entry: map[string]interface{}{
					"field1": "text about something",
					"field2": float64(1234),
					"field3": "different text about something",
				},
				filters: map[string]interface{}{
					"field1": map[string]interface{}{
						"value": "about",
						"sign":  "%=%",
					},
					"field2": map[string]interface{}{
						"value": float64(1200),
						"sign":  ">",
					},
				},
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FilterMap(tt.args.entry, tt.args.filters); got != tt.want {
				t.Errorf("FilterMap() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsEntryToKeep(t *testing.T) {
	type args struct {
		entryValue string
		value      string
		sign       string
	}
	tests := []struct {
		name    string
		args    args
		want    bool
		wantErr bool
	}{
		{
			name: "= true",
			args: args{
				entryValue: "text",
				value:      "text",
				sign:       "=",
			},
			want:    true,
			wantErr: false,
		},
		{
			name: "= false",
			args: args{
				entryValue: "text",
				value:      "tt",
				sign:       "=",
			},
			want:    false,
			wantErr: false,
		},
		{
			name: "> true",
			args: args{
				entryValue: "text",
				value:      "text2",
				sign:       "<",
			},
			want:    true,
			wantErr: false,
		},
		{
			name: "< false",
			args: args{
				entryValue: "text",
				value:      "tt",
				sign:       ">",
			},
			want:    false,
			wantErr: false,
		},
		{
			name: "%= true",
			args: args{
				entryValue: "text",
				value:      "xt",
				sign:       "%=",
			},
			want:    true,
			wantErr: false,
		},
		{
			name: "=% false",
			args: args{
				entryValue: "text",
				value:      "xt",
				sign:       "=%",
			},
			want:    false,
			wantErr: false,
		},
		{
			name: "wrong comparator",
			args: args{
				entryValue: "text",
				value:      "xt",
				sign:       "=%=%=",
			},
			want:    false,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IsEntryToKeep(tt.args.entryValue, tt.args.value, tt.args.sign)
			if (err != nil) != tt.wantErr {
				t.Errorf("IsEntryToKeep() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("IsEntryToKeep() = %v, want %v", got, tt.want)
			}
		})
	}
}
