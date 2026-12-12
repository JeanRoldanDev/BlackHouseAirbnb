package parser

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

// Realistic Airbnb Upcoming-style sheet: title rows, Fecha de llegada, Estado,
// empty Amount with Paid out filled, and mixed Tipos.
func buildRealisticPendingXLSX(t *testing.T) []byte {
	t.Helper()
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	_ = f.SetCellValue(sheet, "A1", "Upcoming earnings")
	_ = f.SetCellValue(sheet, "A2", "")
	headers := []string{
		"Confirmation code",
		"Fecha de llegada",
		"Guest",
		"Amount",
		"Host fee",
		"Cleaning fee",
		"Pet fee",
		"Paid out",
		"Type",
		"Estado",
		"Listing",
	}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		_ = f.SetCellValue(sheet, cell, h)
	}
	data := [][]any{
		{"HM1", "2026-12-05", "Diego", 420, 12.6, 45, 0, 477.6, "Reservation", "Confirmada", "Black House"},
		{"HM2", "2026-12-02", "Valeria", 680, 20.4, 45, 35, 780.4, "Reservation", "Confirmada", "Black House"},
		// Amount empty — Paid out filled (common on some adjustment lines)
		{"HM2", "2026-12-03", "Valeria", "", 0, 0, 0, -45, "Resolution Adjustment", "Confirmada", "Black House"},
		// Tax line: no confirmation code, amount empty, paid out set
		{"", "2026-12-01", "", "", 0, 0, 0, 28.5, "Occupancy taxes", "Pendiente", "Black House"},
		// Cancellation-style row
		{"HM3", "2026-11-20", "Luis", 0, 0, 0, 0, 0, "Cancellation", "Cancelada", "Black House"},
		// Summary junk that should be skipped, not abort the file
		{"", "", "TOTAL", "", "", "", "", "1241.5", "", "", ""},
	}
	for r, row := range data {
		for c, val := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+4)
			_ = f.SetCellValue(sheet, cell, val)
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestParsePendingEmptyAmountUsesPaidOut(t *testing.T) {
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	headers := []string{"Confirmation code", "Fecha", "Guest", "Amount", "Paid out", "Type", "Estado"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	data := [][]any{
		{"HM1", "2026-12-05", "Diego", 420, 477.6, "Reservation", "Confirmada"},
		{"HM2", "2026-12-03", "Valeria", "", -45, "Resolution Adjustment", "Confirmada"},
		{"", "2026-12-01", "", "", 28.5, "Occupancy taxes", "Pendiente"},
		{"", "", "TOTAL", "", 100, "", ""},
	}
	for r, row := range data {
		for c, val := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			_ = f.SetCellValue(sheet, cell, val)
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	rows, err := ParsePending(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("ParsePending: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("want 3 rows (skip TOTAL), got %d (%v)", len(rows), err)
	}
}

func TestParsePendingRealisticAirbnbExport(t *testing.T) {
	rows, err := ParsePending(bytes.NewReader(buildRealisticPendingXLSX(t)))
	if err != nil {
		t.Fatalf("ParsePending: %v", err)
	}
	// Expect all 5 real transactions; summary TOTAL skipped.
	if len(rows) != 5 {
		t.Fatalf("want 5 transactions from realistic pending file, got %d: %+v", len(rows), rows)
	}
	types := map[string]int{}
	for _, r := range rows {
		types[r.TransactionType]++
	}
	if types["Reservation"] != 2 {
		t.Errorf("Reservation count=%d", types["Reservation"])
	}
	if types["Resolution Adjustment"] != 1 {
		t.Errorf("missing Resolution Adjustment")
	}
	if types["Occupancy taxes"] != 1 {
		t.Errorf("missing Occupancy taxes")
	}
	if types["Cancellation"] != 1 {
		t.Errorf("missing Cancellation")
	}
}
