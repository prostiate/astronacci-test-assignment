package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/astronacci/voucher-backend/internal/repository"
)

// fakeRepo is an in-memory repository.VoucherRepository used to unit-test the
// handlers without touching a real database — the whole point of the pattern.
type fakeRepo struct {
	exists    bool
	existsErr error
	insertErr error
	inserted  []repository.Voucher
}

func (f *fakeRepo) Exists(_, _ string) (bool, error) {
	return f.exists, f.existsErr
}

func (f *fakeRepo) Insert(v repository.Voucher) error {
	if f.insertErr != nil {
		return f.insertErr
	}
	f.inserted = append(f.inserted, v)
	return nil
}

func serverWith(repo repository.VoucherRepository) http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewServer(repo, logger).Routes()
}

func TestGenerateSurfacesRepositoryError(t *testing.T) {
	h := serverWith(&fakeRepo{insertErr: errors.New("disk full")})
	body := map[string]string{
		"name": "Sarah", "id": "1", "flightNumber": "GA1",
		"date": "2025-07-12", "aircraft": "ATR",
	}
	if rec := do(t, h, "/api/generate", body); rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500 (%s)", rec.Code, rec.Body)
	}
}

func TestGenerateMapsDuplicateToConflict(t *testing.T) {
	h := serverWith(&fakeRepo{insertErr: repository.ErrDuplicateVoucher})
	body := map[string]string{
		"name": "Sarah", "id": "1", "flightNumber": "GA1",
		"date": "2025-07-12", "aircraft": "ATR",
	}
	if rec := do(t, h, "/api/generate", body); rec.Code != http.StatusConflict {
		t.Fatalf("got %d, want 409 (%s)", rec.Code, rec.Body)
	}
}

func TestCheckReportsExistingBatch(t *testing.T) {
	h := serverWith(&fakeRepo{exists: true})
	rec := do(t, h, "/api/check", map[string]string{"flightNumber": "GA1", "date": "2025-07-12"})
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", rec.Code)
	}
	var resp checkResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Exists {
		t.Fatal("expected exists=true")
	}
}
