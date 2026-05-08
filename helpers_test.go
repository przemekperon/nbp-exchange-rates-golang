package nbp

import (
	"testing"
	"time"
)

func TestFormatDate(t *testing.T) {
	d := time.Date(2026, 5, 8, 13, 45, 0, 0, time.UTC)
	if got := FormatDate(d); got != "2026-05-08" {
		t.Errorf("FormatDate = %q", got)
	}
}

func TestParseDate(t *testing.T) {
	d, err := ParseDate("2026-05-08")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.Year() != 2026 || d.Month() != time.May || d.Day() != 8 {
		t.Errorf("ParseDate gave wrong components: %v", d)
	}
}

func TestParseDate_Invalid(t *testing.T) {
	if _, err := ParseDate("nope"); err == nil {
		t.Error("expected error")
	}
}

func TestPointerHelpers(t *testing.T) {
	if *String("a") != "a" {
		t.Error("String")
	}
	if *Int(42) != 42 {
		t.Error("Int")
	}
	if *Float64(3.14) != 3.14 {
		t.Error("Float64")
	}
	if *Bool(true) != true {
		t.Error("Bool")
	}
	now := time.Now()
	if !(*Time(now)).Equal(now) {
		t.Error("Time")
	}
}
