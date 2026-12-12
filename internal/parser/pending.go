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
//   - Pending uses Fecha (or check-in) + fee breakdown + Total/Gross; guest is required for the Pendientes table.
//   - CBV uses Fecha de inicio + Fecha de salida/Noches + Valor pagado por el huésped (stay length + guest payment).
//   - Pending does NOT require end date / nights; CBV does.
//   - Pending rows go to table proximas (replace); CBV rows go to loadups/reservas (append).

var pendingCodeHeaders = []string{
	"código de confirmación", "codigo de confirmacion",
	"número de reserva", "numero de reserva",
	"confirmation code", "reservation number", "confirmation",
}

var pendingDateHeaders = []string{
	"fecha", "fecha de inicio", "fecha de entrada", "fecha entrada",
	"start date", "check-in", "check in", "inicio", "date",
}

var pendingGuestHeaders = []string{
	"huésped", "huesped", "guest", "nombre del huésped", "nombre del huesped", "guest name",
}

var pendingAmountHeaders = []string{
	"monto", "importe", "amount", "ganancias", "earnings",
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
	"total", "total pagado", "paid out", "ganancias brutas", "gross earnings",
}

var pendingTypeHeaders = []string{
	"tipo", "type", "tipo de transacción", "tipo de transaccion",
	"transaction type", "earnings type", "tipo de ingreso",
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
}

// ParsePending reads an Airbnb pending/upcoming earnings Excel (.xlsx).
func ParsePending(r io.Reader) ([]models.ParsedProxima, error) {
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
			"no se reconocieron las columnas del Excel pending; se esperan: código de confirmación, fecha, huésped, monto (y tarifas opcionales)",
		)
	}

	var out []models.ParsedProxima
	for i := headerIdx + 1; i < len(rows); i++ {
		row := rows[i]
		if isBlankRow(row) {
			continue
		}
		parsed, err := parsePendingRow(row, mapping)
		if err != nil {
			return nil, fmt.Errorf("fila %d: %w", i+1, err)
		}
		if parsed == nil {
			continue
		}
		out = append(out, *parsed)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no se encontraron reservas pendientes en el archivo")
	}
	return out, nil
}

func mapPendingHeaders(row []string) (pendingColMap, bool) {
	m := pendingColMap{
		code: -1, date: -1, guest: -1, amount: -1,
		service: -1, cleaning: -1, pet: -1, total: -1, txType: -1,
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
		}
	}
	ok := m.code >= 0 && m.date >= 0 && m.amount >= 0
	return m, ok
}

func parsePendingRow(row []string, m pendingColMap) (*models.ParsedProxima, error) {
	code := cell(row, m.code)
	dateRaw := cell(row, m.date)
	amountRaw := cell(row, m.amount)
	txType := ""
	if m.txType >= 0 {
		txType = cell(row, m.txType)
	}
	if code == "" && dateRaw == "" && amountRaw == "" {
		return nil, nil
	}
	// Other Airbnb types (ajustes, impuestos, etc.) may omit confirmation code.
	if code == "" {
		code = "—"
	}
	if dateRaw == "" {
		return nil, fmt.Errorf("falta fecha")
	}
	date, err := parseDate(dateRaw)
	if err != nil {
		return nil, fmt.Errorf("fecha inválida %q: %w", dateRaw, err)
	}
	amount, err := parseAmount(amountRaw)
	if err != nil {
		return nil, fmt.Errorf("monto inválido %q: %w", amountRaw, err)
	}

	service := 0.0
	if m.service >= 0 && cell(row, m.service) != "" {
		service, err = parseAmount(cell(row, m.service))
		if err != nil {
			return nil, fmt.Errorf("tarifa de servicio inválida: %w", err)
		}
	}
	cleaning := 0.0
	if m.cleaning >= 0 && cell(row, m.cleaning) != "" {
		cleaning, err = parseAmount(cell(row, m.cleaning))
		if err != nil {
			return nil, fmt.Errorf("tarifa de limpieza inválida: %w", err)
		}
	}
	pet := 0.0
	if m.pet >= 0 && cell(row, m.pet) != "" {
		pet, err = parseAmount(cell(row, m.pet))
		if err != nil {
			return nil, fmt.Errorf("tarifa por mascota inválida: %w", err)
		}
	}

	total := amount + service + cleaning + pet
	if m.total >= 0 && cell(row, m.total) != "" {
		total, err = parseAmount(cell(row, m.total))
		if err != nil {
			return nil, fmt.Errorf("total inválido: %w", err)
		}
	}

	guest := "—"
	if m.guest >= 0 {
		if g := cell(row, m.guest); g != "" {
			guest = g
		}
	}

	// If amount mapped to the same column as total (gross-only export), treat amount as net = total.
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
	}, nil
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
