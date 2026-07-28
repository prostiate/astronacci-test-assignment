// Package seats defines aircraft seat layouts and the logic for drawing
// random, non-repeating voucher seats for a given aircraft type.
package seats

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// VouchersPerFlight is the fixed number of seats drawn for every voucher batch.
const VouchersPerFlight = 3

// ErrUnknownAircraft is returned when an aircraft type has no known layout.
var ErrUnknownAircraft = errors.New("unknown aircraft type")

// layout describes the physical seat grid of an aircraft cabin.
type layout struct {
	firstRow int
	lastRow  int
	columns  []string
}

// layouts maps each supported aircraft type to its cabin layout. Keys must
// match the values sent by the frontend dropdown exactly.
var layouts = map[string]layout{
	"ATR":            {firstRow: 1, lastRow: 18, columns: []string{"A", "C", "D", "F"}},
	"Airbus 320":     {firstRow: 1, lastRow: 32, columns: []string{"A", "B", "C", "D", "E", "F"}},
	"Boeing 737 Max": {firstRow: 1, lastRow: 32, columns: []string{"A", "B", "C", "D", "E", "F"}},
}

// SupportedAircraft reports whether the given aircraft type has a known layout.
func SupportedAircraft(aircraft string) bool {
	_, ok := layouts[aircraft]
	return ok
}

// allSeats returns every valid seat label for the aircraft, e.g. "1A", "18F".
func (l layout) allSeats() []string {
	seats := make([]string, 0, (l.lastRow-l.firstRow+1)*len(l.columns))
	for row := l.firstRow; row <= l.lastRow; row++ {
		for _, col := range l.columns {
			seats = append(seats, fmt.Sprintf("%d%s", row, col))
		}
	}
	return seats
}

// Generate draws VouchersPerFlight unique, random seats valid for the given
// aircraft type. It returns ErrUnknownAircraft for unsupported types.
func Generate(aircraft string) ([]string, error) {
	l, ok := layouts[aircraft]
	if !ok {
		return nil, ErrUnknownAircraft
	}

	pool := l.allSeats()
	// Partial Fisher-Yates shuffle: pick the first VouchersPerFlight seats,
	// guaranteeing uniqueness without scanning the whole pool.
	for i := range VouchersPerFlight {
		j := i + rand.IntN(len(pool)-i)
		pool[i], pool[j] = pool[j], pool[i]
	}

	return pool[:VouchersPerFlight], nil
}
