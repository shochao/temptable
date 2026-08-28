package table

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestFahrenheit(t *testing.T) {
	cases := []struct {
		celsius int
		want    float64
	}{
		{-40, -40},
		{0, 32},
		{20, 68},
		{100, 212},
	}
	for _, tc := range cases {
		if got := Fahrenheit(tc.celsius); got != tc.want {
			t.Errorf("Fahrenheit(%d) = %v, want %v", tc.celsius, got, tc.want)
		}
	}
}

func TestRowsInclusive(t *testing.T) {
	rows, err := Rows(0, 20, 10)
	if err != nil {
		t.Fatalf("Rows returned error: %v", err)
	}
	want := []int{0, 10, 20}
	if len(rows) != len(want) {
		t.Fatalf("got %d rows, want %d", len(rows), len(want))
	}
	for i, celsius := range want {
		if rows[i].Celsius != celsius {
			t.Errorf("row %d Celsius = %d, want %d", i, rows[i].Celsius, celsius)
		}
	}
}

func TestRowsStepLargerThanRange(t *testing.T) {
	rows, err := Rows(5, 8, 10)
	if err != nil {
		t.Fatalf("Rows returned error: %v", err)
	}
	if len(rows) != 1 || rows[0].Celsius != 5 {
		t.Fatalf("unexpected rows: %+v", rows)
	}
}

func TestRowsErrors(t *testing.T) {
	cases := []struct {
		name string
		from int
		to   int
		step int
		want error
	}{
		{"zero step", 0, 10, 0, ErrStep},
		{"negative step", 0, 10, -1, ErrStep},
		{"reverse order", 10, 0, 1, ErrOrder},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Rows(tc.from, tc.to, tc.step)
			if !errors.Is(err, tc.want) {
				t.Fatalf("Rows error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestRowsTooMany(t *testing.T) {
	_, err := Rows(0, MaxRows, 1)
	if !errors.Is(err, ErrTooMany) {
		t.Fatalf("Rows error = %v, want %v", err, ErrTooMany)
	}
}

func TestWrite(t *testing.T) {
	rows, err := Rows(0, 10, 10)
	if err != nil {
		t.Fatalf("Rows returned error: %v", err)
	}
	var buf bytes.Buffer
	if err := Write(&buf, rows); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"Celsius  Fahrenheit", "      0        32.0", "     10        50.0"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}
