// Package database is the SQLite-backed implementation of the voucher
// repository. It owns the connection, schema migrations (via goose), and all
// SQL statements so no other package touches SQL.
package database

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"time"

	"github.com/pressly/goose/v3"

	"github.com/astronacci/voucher-backend/internal/repository"

	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// migrationsFS embeds the SQL migration files into the binary so the schema is
// applied automatically at startup — no external goose CLI or files needed.
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

// SQLiteVoucherRepository persists vouchers in a SQLite database.
type SQLiteVoucherRepository struct {
	db *sql.DB
}

// Compile-time assurance that the SQLite type satisfies the repository
// contract the handlers depend on.
var _ repository.VoucherRepository = (*SQLiteVoucherRepository)(nil)

// Open opens (or creates) the SQLite database at path and runs any pending
// migrations. The caller is responsible for calling Close.
func Open(path string) (*SQLiteVoucherRepository, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// SQLite is single-writer; a small pool avoids "database is locked" errors.
	db.SetMaxOpenConns(1)

	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return &SQLiteVoucherRepository{db: db}, nil
}

// migrate applies all embedded goose migrations to the database.
func migrate(db *sql.DB) error {
	goose.SetBaseFS(migrationsFS)
	goose.SetLogger(goose.NopLogger()) // keep our slog output clean
	if err := goose.SetDialect("sqlite3"); err != nil {
		return fmt.Errorf("set migration dialect: %w", err)
	}
	if err := goose.Up(db, "migrations"); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

// Close releases the underlying database connection.
func (r *SQLiteVoucherRepository) Close() error {
	return r.db.Close()
}

// Exists reports whether a voucher batch already exists for the given flight
// number and date. Uses a parameterized query to prevent SQL injection.
func (r *SQLiteVoucherRepository) Exists(flightNumber, flightDate string) (bool, error) {
	const q = `SELECT 1 FROM vouchers WHERE flight_number = ? AND flight_date = ? LIMIT 1`
	var one int
	err := r.db.QueryRow(q, flightNumber, flightDate).Scan(&one)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("check voucher existence: %w", err)
	default:
		return true, nil
	}
}

// Insert stores a new voucher batch. It stamps created_at (ISO 8601, UTC) and
// returns repository.ErrDuplicateVoucher if the flight/date pair is taken.
func (r *SQLiteVoucherRepository) Insert(v repository.Voucher) error {
	const q = `
		INSERT INTO vouchers
			(crew_name, crew_id, flight_number, flight_date, aircraft_type,
			 seat1, seat2, seat3, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	createdAt := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.Exec(q,
		v.CrewName, v.CrewID, v.FlightNumber, v.FlightDate, v.AircraftType,
		v.Seats[0], v.Seats[1], v.Seats[2], createdAt,
	)
	if err != nil {
		// The unique index rejects duplicates even under a race condition.
		if isUniqueViolation(err) {
			return repository.ErrDuplicateVoucher
		}
		return fmt.Errorf("insert voucher: %w", err)
	}
	return nil
}

// isUniqueViolation reports whether err is a SQLite UNIQUE / PRIMARY KEY
// constraint violation, which we translate into repository.ErrDuplicateVoucher.
func isUniqueViolation(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	code := sqliteErr.Code()
	return code == sqlite3.SQLITE_CONSTRAINT_UNIQUE ||
		code == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY
}
