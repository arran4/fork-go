package fmt_test

import (
	"fmt"
	"reflect"
	"testing"
)

func TestFormat(t *testing.T) {
	tests := []struct {
		format string
		args   []any
		want   []string
	}{
		{"Hello %s", []any{"World"}, []string{"Hello ", "World"}},
		{"%d + %d = %d", []any{1, 2, 3}, []string{"1", " + ", "2", " = ", "3"}},
		{"No args", nil, []string{"No args"}},
		{"", nil, []string{}},
	}

	for _, tt := range tests {
		got := []string{}
		for s := range fmt.Format(tt.format, tt.args...) {
			got = append(got, s)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Format(%q, %v) = %v, want %v", tt.format, tt.args, got, tt.want)
		}
	}
}
