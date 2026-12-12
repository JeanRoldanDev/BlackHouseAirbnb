package api

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/internal/db"
	"github.com/JeanRoldanDev/BlackHouseAirbnb/internal/models"
	"github.com/JeanRoldanDev/BlackHouseAirbnb/internal/parser"
)

// Server holds HTTP handlers for the Carga CBV API.
type Server struct {
	Store *db.Store
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// ListLoadups GET /api/loadups
func (s *Server) ListLoadups(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListLoadups()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "no se pudo listar las cargas")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// ListReservas GET /api/reservas
func (s *Server) ListReservas(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListReservas()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "no se pudo listar las reservas")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

type uploadResponse struct {
	Loadup   *models.Loadup   `json:"loadup"`
	Reservas []models.Reserva `json:"reservas"`
}

// UploadCBV POST /api/loadups — multipart field "file".
// Creates one loadup + immutable reservas. No update/delete endpoints exist.
func (s *Server) UploadCBV(w http.ResponseWriter, r *http.Request) {
	const maxBytes = 20 << 20 // 20 MiB
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	if err := r.ParseMultipartForm(maxBytes); err != nil {
		writeError(w, http.StatusBadRequest, "archivo demasiado grande o formulario inválido")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "falta el archivo (campo file)")
		return
	}
	defer file.Close()

	name := filepath.Base(header.Filename)
	ext := strings.ToLower(filepath.Ext(name))
	if ext != ".xlsx" {
		writeError(w, http.StatusBadRequest, "se espera un archivo Excel (.xlsx)")
		return
	}

	parsed, err := parser.ParseCBV(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	loadup, reservas, err := s.Store.InsertLoadupWithReservas(name, parsed)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "no se pudo guardar la carga")
		return
	}
	writeJSON(w, http.StatusCreated, uploadResponse{Loadup: loadup, Reservas: reservas})
}

type proximasUploadResponse struct {
	Count         int              `json:"count"`
	Skipped       int              `json:"skipped"`
	SheetDataRows int              `json:"sheetDataRows"`
	FileName      string           `json:"fileName"`
	Proximas      []models.Proxima `json:"proximas"`
}

// ListProximas GET /api/proximas
func (s *Server) ListProximas(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListProximas()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "no se pudo listar las próximas")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// UploadProximas POST /api/proximas — multipart field "file".
// Parses Airbnb pending Excel, DELETE all proximas, then INSERT. Never writes reservas/loadups.
func (s *Server) UploadProximas(w http.ResponseWriter, r *http.Request) {
	const maxBytes = 20 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	if err := r.ParseMultipartForm(maxBytes); err != nil {
		writeError(w, http.StatusBadRequest, "archivo demasiado grande o formulario inválido")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "falta el archivo (campo file)")
		return
	}
	defer file.Close()

	name := filepath.Base(header.Filename)
	ext := strings.ToLower(filepath.Ext(name))
	if ext != ".xlsx" {
		writeError(w, http.StatusBadRequest, "se espera un archivo Excel (.xlsx) de Airbnb pending")
		return
	}

	parsed, err := parser.ParsePendingDetailed(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	proximas, err := s.Store.ReplaceProximas(parsed.Rows)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "no se pudo guardar las próximas")
		return
	}
	writeJSON(w, http.StatusCreated, proximasUploadResponse{
		Count:         len(proximas),
		Skipped:       parsed.Skipped,
		SheetDataRows: parsed.SheetDataRows,
		FileName:      name,
		Proximas:      proximas,
	})
}

// Routes registers API routes on mux.
func (s *Server) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/api/loadups", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.ListLoadups(w, r)
		case http.MethodPost:
			s.UploadCBV(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		}
	})
	mux.HandleFunc("/api/reservas", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "método no permitido")
			return
		}
		s.ListReservas(w, r)
	})
	mux.HandleFunc("/api/proximas", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.ListProximas(w, r)
		case http.MethodPost:
			s.UploadProximas(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "método no permitido")
		}
	})
}
