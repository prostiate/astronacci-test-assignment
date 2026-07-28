// Package handlers wires HTTP route handlers to the voucher repository and the
// seat generator. It owns request/response shapes, validation, and consistent
// JSON error formatting. It depends on the repository interface only, so it is
// fully testable with a fake repository.
package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/astronacci/voucher-backend/internal/repository"
	"github.com/astronacci/voucher-backend/internal/seats"
	"github.com/astronacci/voucher-backend/internal/utils"
)

// Server holds the dependencies shared by all handlers.
type Server struct {
	repo   repository.VoucherRepository
	logger *slog.Logger
}

// NewServer creates a Server backed by the given voucher repository.
func NewServer(repo repository.VoucherRepository, logger *slog.Logger) *Server {
	return &Server{repo: repo, logger: logger}
}

// Routes returns the HTTP handler with all routes and middleware applied.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/check", s.handleCheck)
	mux.HandleFunc("POST /api/generate", s.handleGenerate)
	mux.HandleFunc("GET /api/health", s.handleHealth)
	return utils.WithCommonHeaders(mux)
}

// ---- Request / response shapes ----

type checkRequest struct {
	FlightNumber string `json:"flightNumber"`
	Date         string `json:"date"`
}

type checkResponse struct {
	Exists bool `json:"exists"`
}

type generateRequest struct {
	Name         string `json:"name"`
	ID           string `json:"id"`
	FlightNumber string `json:"flightNumber"`
	Date         string `json:"date"`
	Aircraft     string `json:"aircraft"`
}

type generateResponse struct {
	Success bool     `json:"success"`
	Seats   []string `json:"seats"`
}

// ---- Handlers ----

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	utils.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	req, err := utils.DecodeJSON[checkRequest](r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request body. Please send valid JSON.")
		return
	}

	req.FlightNumber = strings.TrimSpace(req.FlightNumber)
	req.Date = strings.TrimSpace(req.Date)
	if msg, ok := validateFlight(req.FlightNumber, req.Date); !ok {
		utils.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	exists, err := s.repo.Exists(req.FlightNumber, req.Date)
	if err != nil {
		s.logger.Error("check vouchers", "error", err)
		utils.WriteError(w, http.StatusInternalServerError, "Something went wrong while checking vouchers.")
		return
	}
	utils.WriteJSON(w, http.StatusOK, checkResponse{Exists: exists})
}

func (s *Server) handleGenerate(w http.ResponseWriter, r *http.Request) {
	req, err := utils.DecodeJSON[generateRequest](r)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request body. Please send valid JSON.")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.ID = strings.TrimSpace(req.ID)
	req.FlightNumber = strings.TrimSpace(req.FlightNumber)
	req.Date = strings.TrimSpace(req.Date)
	req.Aircraft = strings.TrimSpace(req.Aircraft)

	if msg, ok := validateGenerate(req); !ok {
		utils.WriteError(w, http.StatusBadRequest, msg)
		return
	}

	chosen, err := seats.Generate(req.Aircraft)
	if err != nil {
		// Aircraft is validated above, so this is unexpected.
		s.logger.Error("generate seats", "error", err)
		utils.WriteError(w, http.StatusInternalServerError, "Could not generate seats for this aircraft.")
		return
	}

	err = s.repo.Insert(repository.Voucher{
		CrewName:     req.Name,
		CrewID:       req.ID,
		FlightNumber: req.FlightNumber,
		FlightDate:   req.Date,
		AircraftType: req.Aircraft,
		Seats:        [3]string{chosen[0], chosen[1], chosen[2]},
	})
	switch {
	case errors.Is(err, repository.ErrDuplicateVoucher):
		utils.WriteError(w, http.StatusConflict,
			"Vouchers have already been generated for flight "+req.FlightNumber+" on "+req.Date+".")
		return
	case err != nil:
		s.logger.Error("insert voucher", "error", err)
		utils.WriteError(w, http.StatusInternalServerError, "Something went wrong while saving the vouchers.")
		return
	}

	utils.WriteJSON(w, http.StatusOK, generateResponse{Success: true, Seats: chosen})
}

// ---- Validation ----

// validateFlight validates the fields shared by both endpoints.
func validateFlight(flightNumber, date string) (string, bool) {
	if flightNumber == "" {
		return "Flight number is required.", false
	}
	if date == "" {
		return "Flight date is required.", false
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return "Flight date must be in YYYY-MM-DD format.", false
	}
	return "", true
}

func validateGenerate(req generateRequest) (string, bool) {
	if req.Name == "" {
		return "Crew name is required.", false
	}
	if req.ID == "" {
		return "Crew ID is required.", false
	}
	if msg, ok := validateFlight(req.FlightNumber, req.Date); !ok {
		return msg, false
	}
	if !seats.SupportedAircraft(req.Aircraft) {
		return "Aircraft type must be one of: ATR, Airbus 320, Boeing 737 Max.", false
	}
	return "", true
}
