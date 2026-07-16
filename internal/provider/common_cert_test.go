// Copyright IBM Corp. 2017, 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"
	"time"
)

func TestAddHours(t *testing.T) {
	base := time.Date(2026, time.July, 16, 0, 0, 0, 0, time.UTC)

	// A validity period large enough to overflow time.Duration's int64
	// nanosecond range (~292 years, i.e. ~2562047.8 hours) when multiplied by
	// time.Hour. See issue #554.
	const overflowingHours = int64(3_000_000)

	tests := map[string]struct {
		hours     int64
		wantAfter bool // whether the result must be after base
	}{
		"small positive":            {hours: 24, wantAfter: true},
		"small negative":            {hours: -24, wantAfter: false},
		"large positive (overflow)": {hours: overflowingHours, wantAfter: true},
		"large negative (overflow)": {hours: -overflowingHours, wantAfter: false},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := addHours(base, tc.hours)

			if tc.wantAfter && !got.After(base) {
				t.Fatalf("addHours(base, %d) = %s, want a time after %s", tc.hours, got, base)
			}
			if !tc.wantAfter && !got.Before(base) {
				t.Fatalf("addHours(base, %d) = %s, want a time before %s", tc.hours, got, base)
			}

			want := base.AddDate(0, 0, int(tc.hours/24)).Add(time.Duration(tc.hours%24) * time.Hour)
			if !got.Equal(want) {
				t.Fatalf("addHours(base, %d) = %s, want %s", tc.hours, got, want)
			}
		})
	}
}
