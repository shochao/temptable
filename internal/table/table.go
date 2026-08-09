package table

import (
	"errors"
	"fmt"
	"io"
)

const MaxRows = 10000

var (
	ErrStep    = errors.New("step must be positive")
	ErrOrder   = errors.New("from must not exceed to")
	ErrTooMany = errors.New("requested range is too large")
)

// Row is one Celsius value and its Fahrenheit equivalent.
type Row struct {
	Celsius    int
	Fahrenheit float64
}

// Fahrenheit converts a Celsius value to Fahrenheit.
func Fahrenheit(celsius int) float64 {
	return float64(celsius)*9/5 + 32
}

// Rows builds an inclusive Celsius table from from to to using step.
func Rows(from, to, step int) ([]Row, error) {
	if step <= 0 {
		return nil, ErrStep
	}
	if from > to {
		return nil, ErrOrder
	}

	span := int64(to) - int64(from)
	count := span/int64(step) + 1
	if count > MaxRows {
		return nil, ErrTooMany
	}

	rows := make([]Row, 0, int(count))
	for i := int64(0); i < count; i++ {
		celsius := int64(from) + i*int64(step)
		rows = append(rows, Row{
			Celsius:    int(celsius),
			Fahrenheit: Fahrenheit(int(celsius)),
		})
	}
	return rows, nil
}

// Write prints rows as a fixed-width text table.
func Write(w io.Writer, rows []Row) error {
	if _, err := fmt.Fprintln(w, "Celsius  Fahrenheit"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "-------  ----------"); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintf(w, "%7d  %10.1f\n", row.Celsius, row.Fahrenheit); err != nil {
			return err
		}
	}
	return nil
}
