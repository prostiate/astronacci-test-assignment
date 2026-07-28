-- +goose Up
-- Create the vouchers table and a uniqueness guard so a flight can only have
-- one voucher batch per date (enforced at the database level, race-safe).
CREATE TABLE IF NOT EXISTS vouchers (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	crew_name     TEXT NOT NULL,
	crew_id       TEXT NOT NULL,
	flight_number TEXT NOT NULL,
	flight_date   TEXT NOT NULL,
	aircraft_type TEXT NOT NULL,
	seat1         TEXT NOT NULL,
	seat2         TEXT NOT NULL,
	seat3         TEXT NOT NULL,
	created_at    TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_vouchers_flight_date
	ON vouchers (flight_number, flight_date);

-- +goose Down
DROP INDEX IF EXISTS idx_vouchers_flight_date;
DROP TABLE IF EXISTS vouchers;
