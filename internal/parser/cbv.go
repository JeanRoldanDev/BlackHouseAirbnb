package parser

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/internal/models"
	"github.com/xuri/excelize/v2"
)

// Expected CBV columns (Spanish Airbnb host export variants + English aliases).
// Required logical fields:
//   - reservation number (código de confirmación / número de reserva)
//   - start date (fecha de inicio / entrada)
//   - end date (fecha de salida) OR nights (noches) to derive end date
//   - amount paid (valor pagado / ganancias / importe / gross earnings)
// Stay days come from an explicit nights/días column, or end−start when end is present.

var reservationHeaders = []string{
	"código de confirmación", "codigo de confirmacion",
	"número de reserva", "numero de reserva",
	"confirmation code", "reservation number", "confirmation",
}

var startHeaders = []string{
	"fecha de inicio", "fecha de entrada", "fecha entrada",
	"start date", "check-in", "check in", "inicio",
}

var endHeaders = []string{
	"fecha de salida", "fecha de fin", "fecha salida",
	"end date", "check-out", "check out", "salida",
}

var nightsHeaders = []string{
	"número de días de estadía", "numero de dias de estadia",
	"número de noches", "numero de noches", "noches", "días", "dias",
	"nights", "stay days", "# of nights",
}

var amountHeaders = []string{
	"valor pagado por el huésped", "valor pagado por el huesped",
	"valor pagado", "ganancias brutas", "ganancias", "importe",
	"amount", "gross earnings", "earnings", "paid out", "amount paid",
}

// ParseCBV reads an Airbnb CBV Excel (.xlsx) stream and returns reservation rows.
func ParseCBV(r io.Reader) ([]models.ParsedReservation, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("archivo Excel inválido: %w", err)
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("el archivo no contiene hojas")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer la hoja: %w", err)
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("el archivo no tiene filas de reservas")
	}

	headerIdx := -1
	var mapping colMap
	for i, row := range rows {
		if m, ok := mapHeaders(row); ok {
			headerIdx = i
			mapping = m
			break
		}
	}
	if headerIdx < 0 {
		return nil, fmt.Errorf(
			"no se reconocieron las columnas del CBV; se esperan: número de reserva, fecha de inicio, fecha de salida (o noches), valor pagado",
		)
	}

	var out []models.ParsedReservation
	for i := headerIdx + 1; i < len(rows); i++ {
		row := rows[i]
		if isBlankRow(row) {
			continue
		}
		parsed, err := parseRow(row, mapping)
		if err != nil {
			return nil, fmt.Errorf("fila %d: %w", i+1, err)
		}
		if parsed == nil {
			continue
		}
		out = append(out, *parsed)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no se encontraron reservas en el archivo")
	}
	return out, nil
}

type colMap struct {
	reservation int
	start       int
	end         int
	nights      int
	amount      int
}

func mapHeaders(row []string) (colMap, bool) {
	m := colMap{reservation: -1, start: -1, end: -1, nights: -1, amount: -1}
	for i, cell := range row {
		key := normalizeHeader(cell)
		if key == "" {
			continue
		}
		switch {
		case m.reservation < 0 && matchAny(key, reservationHeaders):
			m.reservation = i
		case m.start < 0 && matchAny(key, startHeaders):
			m.start = i
		case m.end < 0 && matchAny(key, endHeaders):
			m.end = i
		case m.nights < 0 && matchAny(key, nightsHeaders):
			m.nights = i
		case m.amount < 0 && matchAny(key, amountHeaders):
			m.amount = i
		}
	}
	ok := m.reservation >= 0 && m.start >= 0 && m.amount >= 0 && (m.end >= 0 || m.nights >= 0)
	return m, ok
}

func normalizeHeader(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.ReplaceAll(s, "á", "a")
	s = strings.ReplaceAll(s, "é", "e")
	s = strings.ReplaceAll(s, "í", "i")
	s = strings.ReplaceAll(s, "ó", "o")
	s = strings.ReplaceAll(s, "ú", "u")
	s = strings.ReplaceAll(s, "ñ", "n")
	return s
}

func matchAny(key string, aliases []string) bool {
	for _, alias := range aliases {
		if key == normalizeHeader(alias) {
			return true
		}
	}
	return false
}

func isBlankRow(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func cell(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func parseRow(row []string, m colMap) (*models.ParsedReservation, error) {
	code := cell(row, m.reservation)
	startRaw := cell(row, m.start)
	amountRaw := cell(row, m.amount)
	if code == "" && startRaw == "" && amountRaw == "" {
		return nil, nil
	}
	if code == "" {
		return nil, fmt.Errorf("falta número de reserva")
	}
	start, err := parseDate(startRaw)
	if err != nil {
		return nil, fmt.Errorf("fecha de inicio inválida %q: %w", startRaw, err)
	}

	var end time.Time
	var stayDays int
	if m.end >= 0 && cell(row, m.end) != "" {
		end, err = parseDate(cell(row, m.end))
		if err != nil {
			return nil, fmt.Errorf("fecha de salida inválida: %w", err)
		}
		stayDays = int(math.Round(end.Sub(start).Hours() / 24))
		if stayDays < 0 {
			return nil, fmt.Errorf("fecha de salida anterior al inicio")
		}
	}
	if m.nights >= 0 && cell(row, m.nights) != "" {
		nights, err := parseInt(cell(row, m.nights))
		if err != nil {
			return nil, fmt.Errorf("noches inválidas: %w", err)
		}
		if stayDays == 0 {
			stayDays = nights
			end = start.AddDate(0, 0, nights)
		} else if nights > 0 && nights != stayDays {
			// Prefer explicit nights column when both are present.
			stayDays = nights
			end = start.AddDate(0, 0, nights)
		}
	}
	if stayDays == 0 || end.IsZero() {
		return nil, fmt.Errorf("faltan días de estadía o fecha de salida")
	}

	amount, err := parseAmount(amountRaw)
	if err != nil {
		return nil, fmt.Errorf("valor pagado inválido %q: %w", amountRaw, err)
	}

	return &models.ParsedReservation{
		StartDate:         start.Format("2006-01-02"),
		EndDate:           end.Format("2006-01-02"),
		StayDays:          stayDays,
		ReservationNumber: code,
		AmountPaid:        amount,
	}, nil
}

func parseDate(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, fmt.Errorf("vacía")
	}
	layouts := []string{
		"2006-01-02",
		"02/01/2006",
		"2/1/2006",
		"01/02/2006",
		"1/2/2006",
		"02-01-2006",
		"2006/01/02",
		"02 Jan 2006",
		"2 Jan 2006",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, raw, time.UTC); err == nil {
			return t, nil
		}
	}
	// Excel serial date as plain number string.
	if n, err := strconv.ParseFloat(raw, 64); err == nil && n > 20000 && n < 80000 {
		// Excel epoch 1899-12-30 (with Lotus 1900 bug compatibility used by excelize).
		base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
		days := int(math.Floor(n))
		return base.AddDate(0, 0, days), nil
	}
	return time.Time{}, fmt.Errorf("formato no reconocido")
}

func parseInt(raw string) (int, error) {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, ",", ""))
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, err
	}
	return int(math.Round(f)), nil
}

func parseAmount(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.ReplaceAll(raw, "$", "")
	raw = strings.ReplaceAll(raw, "USD", "")
	raw = strings.ReplaceAll(raw, "EUR", "")
	raw = strings.ReplaceAll(raw, "€", "")
	raw = strings.TrimSpace(raw)
	// Support both 1.234,56 and 1,234.56
	if strings.Contains(raw, ",") && strings.Contains(raw, ".") {
		if strings.LastIndex(raw, ",") > strings.LastIndex(raw, ".") {
			raw = strings.ReplaceAll(raw, ".", "")
			raw = strings.ReplaceAll(raw, ",", ".")
		} else {
			raw = strings.ReplaceAll(raw, ",", "")
		}
	} else if strings.Contains(raw, ",") {
		parts := strings.Split(raw, ",")
		if len(parts) == 2 && len(parts[1]) <= 2 {
			raw = strings.ReplaceAll(raw, ",", ".")
		} else {
			raw = strings.ReplaceAll(raw, ",", "")
		}
	}
	return strconv.ParseFloat(strings.TrimSpace(raw), 64)
}
