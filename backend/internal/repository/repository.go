// Package repository defines the storage-agnostic contract for persisting
// voucher batches. The application layer (HTTP handlers) depends only on these
// types, never on a concrete database, which keeps business logic isolated and
// easy to test with a fake implementation.
package repository

import "errors"

// ErrDuplicateVoucher is returned when a voucher batch already exists for the
// same flight number and date.
var ErrDuplicateVoucher = errors.New("vouchers already generated for this flight and date")

// Voucher is a single voucher assignment record in the domain model.
type Voucher struct {
	CrewName     string
	CrewID       string
	FlightNumber string
	FlightDate   string
	AircraftType string
	Seats        [3]string
}

// VoucherRepository abstracts persistence of voucher batches. Any storage
// backend (SQLite, Postgres, an in-memory fake, ...) can satisfy it.
type VoucherRepository interface {
	// Exists reports whether a batch already exists for the flight and date.
	Exists(flightNumber, flightDate string) (bool, error)
	// Insert stores a new batch, returning ErrDuplicateVoucher on conflict.
	Insert(v Voucher) error
}
