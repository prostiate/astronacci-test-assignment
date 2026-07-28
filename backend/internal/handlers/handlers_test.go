package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/astronacci/voucher-backend/internal/database"
)

// newTestServer spins up a Server backed by a throwaway SQLite file.
func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	repo, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { repo.Close() })
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewServer(repo, logger).Routes()
}

// do sends a JSON POST and returns the recorder.
func do(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCheckReturnsFalseThenTrue(t *testing.T) {
	h := newTestServer(t)

	rec := do(t, h, "/api/check", map[string]string{"flightNumber": "GA102", "date": "2025-07-12"})
	if rec.Code != http.StatusOK {
		t.Fatalf("check status: got %d, want 200 (%s)", rec.Code, rec.Body)
	}
	var checkResp checkResponse
	json.Unmarshal(rec.Body.Bytes(), &checkResp)
	if checkResp.Exists {
		t.Fatal("expected exists=false before any generate")
	}

	// Generate, then check should report exists=true.
	genBody := map[string]string{
		"name": "Sarah", "id": "98123", "flightNumber": "GA102",
		"date": "2025-07-12", "aircraft": "Airbus 320",
	}
	if rec := do(t, h, "/api/generate", genBody); rec.Code != http.StatusOK {
		t.Fatalf("generate status: got %d, want 200 (%s)", rec.Code, rec.Body)
	}

	rec = do(t, h, "/api/check", map[string]string{"flightNumber": "GA102", "date": "2025-07-12"})
	json.Unmarshal(rec.Body.Bytes(), &checkResp)
	if !checkResp.Exists {
		t.Fatal("expected exists=true after generate")
	}
}

func TestGenerateReturnsThreeValidSeats(t *testing.T) {
	h := newTestServer(t)
	body := map[string]string{
		"name": "Sarah", "id": "98123", "flightNumber": "GA200",
		"date": "2025-07-12", "aircraft": "ATR",
	}
	rec := do(t, h, "/api/generate", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200 (%s)", rec.Code, rec.Body)
	}
	var resp generateResponse
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if !resp.Success || len(resp.Seats) != 3 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestGenerateRejectsDuplicate(t *testing.T) {
	h := newTestServer(t)
	body := map[string]string{
		"name": "Sarah", "id": "98123", "flightNumber": "GA300",
		"date": "2025-07-12", "aircraft": "Boeing 737 Max",
	}
	if rec := do(t, h, "/api/generate", body); rec.Code != http.StatusOK {
		t.Fatalf("first generate: got %d, want 200", rec.Code)
	}
	rec := do(t, h, "/api/generate", body)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate generate: got %d, want 409 (%s)", rec.Code, rec.Body)
	}
}

func TestGenerateValidatesInput(t *testing.T) {
	h := newTestServer(t)
	cases := []map[string]string{
		{"name": "", "id": "1", "flightNumber": "GA1", "date": "2025-07-12", "aircraft": "ATR"},
		{"name": "A", "id": "1", "flightNumber": "GA1", "date": "12-07-2025", "aircraft": "ATR"},
		{"name": "A", "id": "1", "flightNumber": "GA1", "date": "2025-07-12", "aircraft": "Concorde"},
	}
	for i, c := range cases {
		if rec := do(t, h, "/api/generate", c); rec.Code != http.StatusBadRequest {
			t.Fatalf("case %d: got %d, want 400 (%s)", i, rec.Code, rec.Body)
		}
	}
}
