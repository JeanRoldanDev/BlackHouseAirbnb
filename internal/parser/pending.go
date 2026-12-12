package parser

import (
	"fmt"
	"io"
	"strings"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/internal/models"
	"github.com/xuri/excelize/v2"
)

// Airbnb "Upcoming / Próximos / pending" earnings export columns (Spanish + English).
// Diff vs Carga CBV (paid):
//   - Pending uses Fecha (or arrival/check-in) + fee breakdown + Total/Paid out; guest optional.
//   - CBV uses Fecha de inicio + Fecha de salida/Noches + Valor pagado por el huésped.
//   - Pending does NOT require end date / nights; CBV does.
//   - Pending rows go to table proximas (replace); CBV rows go to loadups/reservas (append).
//
// Row policy: import every recognizable transaction row (all Tipos). Soft-skip blank /
// summary / unparseable rows instead of aborting the whole file — aborting left the UI
// on sample data so Jean saw “solo algunas” transacciones.

var pendingCodeHeaders = []string{
	"código de confirmación", "codigo de confirmacion",
	"número de reserva", "numero de reserva",
	"confirmation code", "reservation number", "confirmation",
}

var pendingDateHeaders = []string{
	"fecha de llegada", "fecha llegada", "arrival date", "arrival",
	"fecha de inicio", "fecha de entrada", "fecha entrada",
	"start date", "check-in", "check in", "inicio",
	"fecha de salida", "fecha salida", "end date", "check-out", "check out",
	"fecha", "date",
}

var pendingGuestHeaders = []string{
	"huésped", "huesped", "guest", "nombre del huésped", "nombre del huesped", "guest name",
}

var pendingAmountHeaders = []string{
	"monto", "importe", "cantidad", "amount", "ganancias", "earnings",
	"valor pagado por el huésped", "valor pagado por el huesped", "valor pagado",
	"gross earnings", "ganancias brutas",
}

var pendingServiceHeaders = []string{
	"tarifa de servicio", "service fee", "comisión", "comision",
	"host fee", "comisión del anfitrión", "comision del anfitrion",
}

var pendingCleaningHeaders = []string{
	"tarifa de limpieza", "cleaning fee", "limpieza",
}

var pendingPetHeaders = []string{
	"tarifa por mascota", "pet fee", "mascota",
}

var pendingTotalHeaders = []string{
	"total", "total pagado", "paid out", "pagado", "ganancias brutas", "gross earnings",
}

var pendingTypeHeaders = []string{
	"tipo", "type", "tipo de transacción", "tipo de transaccion",
	"transaction type", "earnings type", "tipo de ingreso",
}

var pendingStatusHeaders = []string{
	"estado", "status", "estado de la reserva", "reservation status",
	"booking status", "estado del cobro",
}

type pendingColMap struct {
	code     int
	date     int
	guest    int
	amount   int
	service  int
	cleaning int
	pet      int
	total    int
	txType   int
	status   int
}

// ParsePendingResult includes imported rows plus how many sheet rows were skipped.
type ParsePendingResult struct {
	Rows    []models.ParsedProxima
	Skipped int
	// SheetDataRows = non-blank rows after the header (before skip filter).
	SheetDataRows int
}

// ParsePending reads an Airbnb pending/upcoming earnings Excel (.xlsx).
func ParsePending(r io.Reader) ([]models.ParsedProxima, error) {
	res, err := ParsePendingDetailed(r)
	if err != nil {
		return nil, err
	}
	return res.Rows, nil
}

// ParsePendingDetailed is like ParsePending but reports skip/sheet counts.
func ParsePendingDetailed(r io.Reader) (*ParsePendingResult, error) {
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
		return nil, fmt.Errorf("el archivo no tiene filas de reservas pendientes")
	}

	headerIdx := -1
	var mapping pendingColMap
	for i, row := range rows {
		if m, ok := mapPendingHeaders(row); ok {
			headerIdx = i
			mapping = m
			break
		}
	}
	if headerIdx < 0 {
		return nil, fmt.Errorf(
			"no se reconocieron las columnas del Excel pending; se esperan: código de confirmación, fecha (o fecha de llegada), monto o total/paid out",
		)
	}

	out := ParsePendingResult{}
	for i := headerIdx + 1; i < len(rows); i++ {
		row := rows[i]
		if isBlankRow(row) {
			continue
		}
		out.SheetDataRows++
		parsed, skip, err := parsePendingRow(row, mapping)
		if err != nil {
			// Soft-skip bad/summary rows so one junk line does not discard the file.
			out.Skipped++
			continue
		}
		if skip || parsed == nil {
			out.Skipped++
			continue
		}
		out.Rows = append(out.Rows, *parsed)
	}
	if len(out.Rows) == 0 {
		return nil, fmt.Errorf("no se encontraron transacciones pendientes en el archivo")
	}
	return &out, nil
}

func mapPendingHeaders(row []string) (pendingColMap, bool) {
	m := pendingColMap{
		code: -1, date: -1, guest: -1, amount: -1,
		service: -1, cleaning: -1, pet: -1, total: -1, txType: -1, status: -1,
	}
	for i, c := range row {
		key := normalizeHeader(c)
		if key == "" {
			continue
		}
		switch {
		case m.code < 0 && matchAny(key, pendingCodeHeaders):
			m.code = i
		case m.date < 0 && matchAny(key, pendingDateHeaders):
			m.date = i
		case m.guest < 0 && matchAny(key, pendingGuestHeaders):
			m.guest = i
		case m.amount < 0 && matchAny(key, pendingAmountHeaders):
			m.amount = i
		case m.service < 0 && matchAny(key, pendingServiceHeaders):
			m.service = i
		case m.cleaning < 0 && matchAny(key, pendingCleaningHeaders):
			m.cleaning = i
		case m.pet < 0 && matchAny(key, pendingPetHeaders):
			m.pet = i
		case m.total < 0 && matchAny(key, pendingTotalHeaders):
			m.total = i
		case m.txType < 0 && matchAny(key, pendingTypeHeaders):
			m.txType = i
		case m.status < 0 && matchAny(key, pendingStatusHeaders):
			m.status = i
		}
	}
	// Amount can be satisfied by Paid out / Total alone (common on Airbnb exports).
	if m.amount < 0 && m.total >= 0 {
		m.amount = m.total
	}
	ok := m.code >= 0 && m.date >= 0 && m.amount >= 0
	return m, ok
}

func parsePendingRow(row []string, m pendingColMap) (*models.ParsedProxima, bool, error) {
	code := cell(row, m.code)
	dateRaw := cell(row, m.date)
	amountRaw := cell(row, m.amount)
	totalRaw := ""
	if m.total >= 0 {
		totalRaw = cell(row, m.total)
	}
	txType := ""
	if m.txType >= 0 {
		txType = cell(row, m.txType)
	}
	status := ""
	if m.status >= 0 {
		status = cell(row, m.status)
	}

	if code == "" && dateRaw == "" && amountRaw == "" && totalRaw == "" {
		return nil, true, nil
	}
	// Summary / totals rows (no date).
	if dateRaw == "" {
		return nil, true, nil
	}
	date, err := parseDate(dateRaw)
	if err != nil {
		return nil, false, fmt.Errorf("fecha inválida %q: %w", dateRaw, err)
	}

	// Prefer Amount; if empty, fall back to Total / Paid out.
	if strings.TrimSpace(amountRaw) == "" {
		amountRaw = totalRaw
	}
	if strings.TrimSpace(amountRaw) == "" {
		return nil, true, nil
	}
	amount, err := parseAmount(amountRaw)
	if err != nil {
		return nil, false, fmt.Errorf("monto inválido %q: %w", amountRaw, err)
	}

	if code == "" {
		code = "—"
	}

	service := 0.0
	if m.service >= 0 && cell(row, m.service) != "" {
		service, err = parseAmount(cell(row, m.service))
		if err != nil {
			return nil, false, fmt.Errorf("tarifa de servicio inválida: %w", err)
		}
	}
	cleaning := 0.0
	if m.cleaning >= 0 && cell(row, m.cleaning) != "" {
		cleaning, err = parseAmount(cell(row, m.cleaning))
		if err != nil {
			return nil, false, fmt.Errorf("tarifa de limpieza inválida: %w", err)
		}
	}
	pet := 0.0
	if m.pet >= 0 && cell(row, m.pet) != "" {
		pet, err = parseAmount(cell(row, m.pet))
		if err != nil {
			return nil, false, fmt.Errorf("tarifa por mascota inválida: %w", err)
		}
	}

	total := amount + service + cleaning + pet
	if totalRaw != "" {
		if t, err := parseAmount(totalRaw); err == nil {
			total = t
		}
	}

	guest := "—"
	if m.guest >= 0 {
		if g := cell(row, m.guest); g != "" {
			guest = g
		}
	}

	if m.amount == m.total {
		amount = total
		service, cleaning, pet = 0, 0, 0
	}

	if txType == "" {
		txType = "Reserva"
	}

	return &models.ParsedProxima{
		Date:            date.Format("2006-01-02"),
		ReservationCode: code,
		Guest:           guest,
		Amount:          amount,
		ServiceFee:      service,
		CleaningFee:     cleaning,
		PetFee:          pet,
		Total:           total,
		TransactionType: txType,
		Status:          status,
	}, false, nil
}

// DetectPendingFilename returns true when the upload name looks like an Airbnb pending export.
func DetectPendingFilename(name string) bool {
	n := strings.ToLower(name)
	n = strings.ReplaceAll(n, " ", "")
	n = strings.ReplaceAll(n, "_", "")
	n = strings.ReplaceAll(n, "-", "")
	return strings.Contains(n, "pending") ||
		strings.Contains(n, "proxim") ||
		strings.Contains(n, "upcoming") ||
		strings.Contains(n, "pendiente")
}
