package parser

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/model"
)

// Row is one reservation parsed from a CBV CSV, before persistence.
type Row struct {
	CodigoReserva  string
	FechaInicio    string
	FechaSalida    string
	Noches         int
	ValorPagado    float64
	TarifaServicio float64
	TarifaLimpieza float64
	TarifaMascota  float64
	IngresosBrutos float64
	Huesped        string
	Total          float64
	Type           string
	Estado         string
}

// ParseResult includes imported rows plus soft-skipped sheet rows.
type ParseResult struct {
	Rows          []Row
	Skipped       int
	SheetDataRows int
}

var reservationHeaders = []string{
	"código de confirmación", "codigo de confirmacion",
	"número de reserva", "numero de reserva",
	"confirmation code", "reservation number",
}

var startHeaders = []string{
	"fecha de llegada", "fecha llegada", "arrival date", "arrival",
	"fecha de inicio", "fecha de entrada", "fecha entrada",
	"start date", "check-in", "check in", "fecha", "date",
}

var endHeaders = []string{
	"fecha de salida", "fecha de fin", "end date", "check-out", "check out",
}

var nightsHeaders = []string{
	"noches", "número de noches", "numero de noches", "nights", "# of nights",
}

var amountHeaders = []string{
	"valor pagado por el huésped", "valor pagado por el huesped",
	"valor pagado", "monto", "amount", "ganancias", "gross earnings",
}

var guestHeaders = []string{"huésped", "huesped", "guest", "nombre del huésped"}

var serviceHeaders = []string{
	"tarifa de servicio", "tarifa por servicio", "service fee", "comisión", "host fee",
}

var grossHeaders = []string{"ingresos brutos", "ingresos bruto"}

var cleaningHeaders = []string{"tarifa de limpieza", "cleaning fee", "limpieza"}

var petHeaders = []string{"tarifa por mascotas", "tarifa por mascota", "pet fee", "mascota"}

var totalHeaders = []string{"total", "total pagado", "paid out"}

var kindHeaders = []string{"tipo", "type"}

var statusHeaders = []string{
	"estado", "status", "estado de la reserva", "reservation status", "booking status",
}

// ParseCSV reads an Airbnb CBV CSV. The stored total is the host amount
// (monto) only. Cleaning, pet, and the Airbnb fee stay in their own fields.
func ParseCSV(r io.Reader) ([]Row, error) {
	res, err := ParseCSVDetailed(r)
	if err != nil {
		return nil, err
	}
	return res.Rows, nil
}

// ParseCSVDetailed is like ParseCSV but reports soft-skipped rows.
// One bad/summary line does not abort the whole file (that left the UI on
// stale sample data so Jean saw “faltan transacciones”).
func ParseCSVDetailed(r io.Reader) (*ParseResult, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	grid, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("el CSV no se pudo leer: %w", err)
	}
	if len(grid) > 0 && len(grid[0]) > 0 {
		grid[0][0] = strings.TrimPrefix(grid[0][0], "\uFEFF")
	}
	if len(grid) < 2 {
		return nil, fmt.Errorf("el CSV no tiene filas de datos")
	}

	headerIdx := -1
	var mapping colMap
	limit := len(grid)
	if limit > 5 {
		limit = 5
	}
	for i := 0; i < limit; i++ {
		if m, ok := mapHeaders(grid[i]); ok {
			headerIdx = i
			mapping = m
			break
		}
	}
	if headerIdx < 0 {
		return nil, fmt.Errorf("no se reconocieron columnas CBV (código, fecha de inicio/llegada, valor pagado o total)")
	}

	out := &ParseResult{}
	for i := headerIdx + 1; i < len(grid); i++ {
		row := grid[i]
		if isBlank(row) {
			continue
		}
		out.SheetDataRows++
		parsed, skip, err := parseRow(row, mapping)
		if err != nil || skip {
			out.Skipped++
			continue
		}
		out.Rows = append(out.Rows, parsed)
	}
	if len(out.Rows) == 0 {
		return nil, fmt.Errorf("no se encontraron reservas en el CSV")
	}
	return out, nil
}

type colMap struct {
	reservation int
	start       int
	end         int
	nights      int
	amount      int
	guest       int
	service     int
	cleaning    int
	pet         int
	gross       int
	total       int
	kind        int
	status      int
}

func mapHeaders(row []string) (colMap, bool) {
	m := colMap{
		reservation: -1, start: -1, end: -1, nights: -1, amount: -1,
		guest: -1, service: -1, cleaning: -1, pet: -1, gross: -1, total: -1, kind: -1, status: -1,
	}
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
		case m.guest < 0 && matchAny(key, guestHeaders):
			m.guest = i
		case m.service < 0 && matchAny(key, serviceHeaders):
			m.service = i
		case m.cleaning < 0 && matchAny(key, cleaningHeaders):
			m.cleaning = i
		case m.pet < 0 && matchAny(key, petHeaders):
			m.pet = i
		case m.gross < 0 && matchAny(key, grossHeaders):
			m.gross = i
		case m.total < 0 && matchAny(key, totalHeaders):
			m.total = i
		case m.kind < 0 && matchAny(key, kindHeaders):
			m.kind = i
		case m.status < 0 && matchAny(key, statusHeaders):
			m.status = i
		}
	}
	ok := m.reservation >= 0 && m.start >= 0 && (m.amount >= 0 || m.total >= 0)
	return m, ok
}

func normalizeHeader(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	replacer := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n",
	)
	return replacer.Replace(s)
}

func matchAny(key string, aliases []string) bool {
	for _, alias := range aliases {
		if key == normalizeHeader(alias) {
			return true
		}
	}
	return false
}

func isBlank(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func transactionType(raw string) string {
	raw = strings.TrimSpace(raw)
	switch normalizeHeader(raw) {
	case "", "reservacion", "reserva", "reservation", "booking":
		return model.TypeReservation
	case "pago de la resolucion", "pago de solucion", "resolution", "resolucion":
		return model.TypeResolution
	default:
		// Keep Airbnb labels (Ajuste de resolución, Impuestos, Cancelación, …)
		// so they stay distinct under (codigo, type) and show up in Próximos.
		return raw
	}
}

func cell(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func parseRow(row []string, m colMap) (Row, bool, error) {
	code := cell(row, m.reservation)
	startRaw := cell(row, m.start)
	amountRaw := ""
	if m.amount >= 0 {
		amountRaw = cell(row, m.amount)
	}
	totalRaw := ""
	if m.total >= 0 {
		totalRaw = cell(row, m.total)
	}
	if code == "" && startRaw == "" && amountRaw == "" && totalRaw == "" {
		return Row{}, true, nil
	}
	// Soft-skip summary / total lines (no date) instead of aborting the file.
	if startRaw == "" {
		return Row{}, true, nil
	}
	start, err := parseDate(startRaw)
	if err != nil {
		return Row{}, false, fmt.Errorf("fecha de inicio inválida %q", startRaw)
	}
	// Occupancy-tax / fee lines often leave confirmation code blank.
	if code == "" {
		code = "—"
	}

	out := Row{
		CodigoReserva: code,
		FechaInicio:   start.Format("2006-01-02"),
		Huesped:       cell(row, m.guest),
		Type:          transactionType(cell(row, m.kind)),
		Estado:        cell(row, m.status),
	}
	if m.end >= 0 && cell(row, m.end) != "" {
		end, err := parseDate(cell(row, m.end))
		if err != nil {
			return Row{}, false, fmt.Errorf("fecha de salida inválida")
		}
		out.FechaSalida = end.Format("2006-01-02")
		out.Noches = int(math.Round(end.Sub(start).Hours() / 24))
	}
	if m.nights >= 0 && cell(row, m.nights) != "" {
		nights, err := parseInt(cell(row, m.nights))
		if err != nil {
			return Row{}, false, fmt.Errorf("noches inválidas")
		}
		out.Noches = nights
		if out.FechaSalida == "" {
			out.FechaSalida = start.AddDate(0, 0, nights).Format("2006-01-02")
		}
	}
	// Amount wins when it has a value. An empty Amount falls back to Total
	// or Paid out so a blank host-amount cell does not drop the row.
	if amountRaw == "" {
		amountRaw = totalRaw
	}
	if amountRaw != "" {
		out.ValorPagado, err = parseAmount(amountRaw)
		if err != nil {
			return Row{}, false, fmt.Errorf("valor pagado inválido")
		}
	}
	if m.service >= 0 {
		out.TarifaServicio, err = parseAmount(cell(row, m.service))
		if err != nil {
			return Row{}, false, fmt.Errorf("tarifa de servicio inválida")
		}
	}
	if m.cleaning >= 0 {
		out.TarifaLimpieza, err = parseAmount(cell(row, m.cleaning))
		if err != nil {
			return Row{}, false, fmt.Errorf("tarifa de limpieza inválida")
		}
	}
	if m.pet >= 0 {
		out.TarifaMascota, err = parseAmount(cell(row, m.pet))
		if err != nil {
			return Row{}, false, fmt.Errorf("tarifa por mascota inválida")
		}
	}
	if m.gross >= 0 && cell(row, m.gross) != "" {
		out.IngresosBrutos, err = parseAmount(cell(row, m.gross))
		if err != nil {
			return Row{}, false, fmt.Errorf("ingresos brutos inválidos")
		}
		out.IngresosBrutos = math.Round(out.IngresosBrutos*100) / 100
	}
	out.Total = math.Round(out.ValorPagado*100) / 100
	return out, false, nil
}

func parseDate(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	layouts := []string{
		"2006-01-02",
		"01/02/2006",
		"1/2/2006",
		"02-01-2006",
		"2006/01/02",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, raw, time.UTC); err == nil {
			return t, nil
		}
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
	if raw == "" {
		return 0, nil
	}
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
