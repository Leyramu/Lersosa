package ptrutil

import "testing"

func TestCloneNil(t *testing.T) {
	if got := Clone[string](nil); got != nil {
		t.Fatalf("Clone(nil) = %v, want nil", got)
	}
}

func TestClonePreservesZeroValue(t *testing.T) {
	value := ""
	got := Clone(&value)
	if got == nil || *got != "" {
		t.Fatalf("Clone(&empty) = %v, want non-nil empty string", got)
	}
	if got == &value {
		t.Fatal("Clone(&empty) retained the input pointer")
	}
}

func TestCloneDoesNotAlias(t *testing.T) {
	value := int64(42)
	got := Clone(&value)
	if got == nil || *got != value || got == &value {
		t.Fatalf("Clone(&value) = %v, want independent pointer to %d", got, value)
	}
	*got = 7
	if value != 42 {
		t.Fatalf("input changed to %d after writing clone", value)
	}
}

func TestFromPointerValues(t *testing.T) {
	empty := ""
	falseValue := false
	cases := []struct {
		name string
		got  any
		want any
	}{
		{"nil string", From((*string)(nil)), ""},
		{"empty string", From(&empty), ""},
		{"string", From(new("text")), "text"},
		{"nil int32", From((*int32)(nil)), int32(0)},
		{"int32", From(new(int32(7))), int32(7)},
		{"nil int64", From((*int64)(nil)), int64(0)},
		{"int64", From(new(int64(-9))), int64(-9)},
		{"nil float64", From((*float64)(nil)), float64(0)},
		{"float64", From(new(1.25)), float64(1.25)},
		{"nil bool", From((*bool)(nil)), false},
		{"false", From(&falseValue), false},
		{"true", From(new(true)), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Fatalf("From() = %v, want %v", tc.got, tc.want)
			}
		})
	}
}
