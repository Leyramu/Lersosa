package timeutil

import (
	"testing"
	"time"
)

func TestFormatOptionalDateTime(t *testing.T) {
	zero := time.Time{}
	local := time.Date(2026, time.September, 23, 14, 5, 6, 750000000, time.FixedZone("UTC+8", 8*60*60))
	cases := []struct {
		name  string
		value *time.Time
		want  *string
	}{
		{name: "nil"},
		{name: "zero", value: &zero},
		{name: "nonzero", value: &local, want: new("2026-09-23 14:05:06")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FormatOptionalDateTime(tc.value)
			if tc.want == nil {
				if got != nil {
					t.Fatalf("FormatOptionalDateTime() = %q, want nil", *got)
				}
				return
			}
			if got == nil || *got != *tc.want {
				t.Fatalf("FormatOptionalDateTime() = %v, want %q", got, *tc.want)
			}
		})
	}
}
