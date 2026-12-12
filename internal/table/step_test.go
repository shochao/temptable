package table

import "testing"

func TestRowsStepPastEnd(t *testing.T) {
	rows, err := Rows(0, 5, 10)
	if err != nil {
		t.Fatalf("Rows returned error: %v", err)
	}
	if len(rows) != 1 || rows[0].Celsius != 0 {
		t.Fatalf("unexpected rows: %+v", rows)
	}
}

func TestRowsStepNotDividingRange(t *testing.T) {
	rows, err := Rows(0, 10, 4)
	if err != nil {
		t.Fatalf("Rows returned error: %v", err)
	}
	want := []int{0, 4, 8}
	if len(rows) != len(want) {
		t.Fatalf("got %d rows, want %d", len(rows), len(want))
	}
	for i, celsius := range want {
		if rows[i].Celsius != celsius {
			t.Errorf("row %d Celsius = %d, want %d", i, rows[i].Celsius, celsius)
		}
	}
}
