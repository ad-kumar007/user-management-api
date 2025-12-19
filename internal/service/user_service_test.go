package service

import (
	"testing"
	"time"
)

func TestCalculateAgeAtDate(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		at       time.Time
		expected int
	}{
		{
			name:     "birthday already occurred this year",
			dob:      time.Date(1990, 3, 15, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2024, 6, 20, 0, 0, 0, 0, time.UTC),
			expected: 34,
		},
		{
			name:     "birthday not yet occurred this year",
			dob:      time.Date(1990, 8, 15, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2024, 6, 20, 0, 0, 0, 0, time.UTC),
			expected: 33,
		},
		{
			name:     "birthday is today",
			dob:      time.Date(1990, 6, 20, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2024, 6, 20, 0, 0, 0, 0, time.UTC),
			expected: 34,
		},
		{
			name:     "birthday is tomorrow",
			dob:      time.Date(1990, 6, 21, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2024, 6, 20, 0, 0, 0, 0, time.UTC),
			expected: 33,
		},
		{
			name:     "same month different day - before birthday",
			dob:      time.Date(2000, 12, 25, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2024, 12, 20, 0, 0, 0, 0, time.UTC),
			expected: 23,
		},
		{
			name:     "same month different day - after birthday",
			dob:      time.Date(2000, 12, 15, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2024, 12, 20, 0, 0, 0, 0, time.UTC),
			expected: 24,
		},
		{
			name:     "newborn - same day",
			dob:      time.Date(2024, 6, 20, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2024, 6, 20, 0, 0, 0, 0, time.UTC),
			expected: 0,
		},
		{
			name:     "leap year birthday - Feb 29",
			dob:      time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2024, 2, 28, 0, 0, 0, 0, time.UTC),
			expected: 23,
		},
		{
			name:     "leap year birthday - after Feb 29",
			dob:      time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC),
			expected: 24,
		},
		{
			name:     "future date of birth returns 0",
			dob:      time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2024, 6, 20, 0, 0, 0, 0, time.UTC),
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateAgeAtDate(tt.dob, tt.at)
			if result != tt.expected {
				t.Errorf("CalculateAgeAtDate(%v, %v) = %d; want %d",
					tt.dob.Format("2006-01-02"),
					tt.at.Format("2006-01-02"),
					result,
					tt.expected)
			}
		})
	}
}

func TestCalculateAge(t *testing.T) {
	// Test that CalculateAge uses current time
	now := time.Now()
	dob := time.Date(now.Year()-25, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	
	age := CalculateAge(dob)
	if age != 25 {
		t.Errorf("CalculateAge for 25 years ago = %d; want 25", age)
	}
}
