package php

import "testing"

// TestDoctrineDefaultTableNames checks the table identifiers used by entity mappings.
func TestDoctrineDefaultTableNames(t *testing.T) {
	for _, tc := range []struct{ class, table string }{
		{"", ""},
		{"City", "cities"},
		{"Day", "days"},
		{"Toy", "toys"},
		{"Class", "classes"},
		{"Box", "boxes"},
		{"Buzz", "buzzes"},
		{"Church", "churches"},
		{"Dish", "dishes"},
		{"UserProfile", "user_profiles"},
	} {
		t.Run(tc.class, func(t *testing.T) {
			if got := phpDefaultTableName(tc.class); got != tc.table {
				t.Fatalf("table = %q, want %q", got, tc.table)
			}
		})
	}
}
