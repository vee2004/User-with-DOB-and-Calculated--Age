package service

import (
    "testing"
    "time"
)

func TestCalculateAge(t *testing.T) {
    tests := []struct {
        name     string
        dob      time.Time
        expected int
    }{
        {
            name:     "birthday already happened this year",
            dob:      time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC),
            expected: 35, // as of Oct 24, 2025
        },
        {
            name:     "birthday not yet this year",
            dob:      time.Date(1990, 11, 15, 0, 0, 0, 0, time.UTC),
            expected: 34, // birthday in November
        },
        {
            name:     "birthday today",
            dob:      time.Date(1990, 10, 24, 0, 0, 0, 0, time.UTC),
            expected: 35,
        },
        {
            name:     "born on leap day - non-leap year",
            dob:      time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC),
            expected: 25,
        },
        {
            name:     "very young person",
            dob:      time.Date(2020, 3, 15, 0, 0, 0, 0, time.UTC),
            expected: 5,
        },
        {
            name:     "person born yesterday",
            dob:      time.Now().AddDate(0, 0, -1),
            expected: 0,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := CalculateAge(tt.dob)
            if got != tt.expected {
                t.Errorf("CalculateAge(%v) = %d; want %d", tt.dob, got, tt.expected)
            }
        })
    }
}

func TestCalculateAge_EdgeCases(t *testing.T) {
    // Test exact birthday
    now := time.Now()
    dobSameDay := time.Date(now.Year()-30, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
    age := CalculateAge(dobSameDay)
    if age != 30 {
        t.Errorf("Expected age 30 for birthday today, got %d", age)
    }

    // Test day before birthday
    dobTomorrow := time.Date(now.Year()-25, now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
    age = CalculateAge(dobTomorrow)
    if age != 24 {
        t.Errorf("Expected age 24 (birthday tomorrow), got %d", age)
    }

    // Test day after birthday
    dobYesterday := time.Date(now.Year()-40, now.Month(), now.Day()-1, 0, 0, 0, 0, time.UTC)
    age = CalculateAge(dobYesterday)
    if age != 40 {
        t.Errorf("Expected age 40 (birthday was yesterday), got %d", age)
    }
}

func BenchmarkCalculateAge(b *testing.B) {
    dob := time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC)
    for i := 0; i < b.N; i++ {
        CalculateAge(dob)
    }
}
