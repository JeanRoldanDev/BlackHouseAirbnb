//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/xuri/excelize/v2"
)

// Generates testdata/airbnb-pending.xlsx — Airbnb Upcoming export with Tipo + Estado
// and a row whose Amount is empty (Paid out / Total only).
func main() {
	root, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	out := filepath.Join(root, "testdata", "airbnb-pending.xlsx")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		panic(err)
	}

	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	headers := []string{
		"Código de confirmación",
		"Fecha",
		"Huésped",
		"Monto",
		"Tarifa de servicio",
		"Tarifa de limpieza",
		"Tarifa por mascota",
		"Total",
		"Tipo",
		"Estado",
		"Anuncio",
	}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}

	data := [][]any{
		{"HMPEND01A", "2026-12-05", "Diego Castro", 420, 12.6, 45, 0, 477.6, "Reserva", "Confirmada", "Black House"},
		{"HMPEND02B", "2026-12-02", "Valeria Núñez", 680, 20.4, 45, 35, 780.4, "Reserva", "Confirmada", "Black House"},
		{"HMPEND03C", "2026-11-28", "Andrés Paredes", 310, 9.3, 40, 0, 359.3, "Reserva", "Confirmada", "Black House"},
		{"HMPEND04D", "2026-11-15", "Camila Ortiz", 890, 26.7, 50, 40, 1006.7, "Reserva", "Confirmada", "Black House"},
		{"HMPEND02B", "2026-12-03", "Valeria Núñez", -45, 0, 0, 0, -45, "Ajuste de resolución", "Confirmada", "Black House"},
		// Amount empty — Total filled (reproduces Jean’s missing-row case)
		{"", "2026-12-01", "—", "", 0, 0, 0, 28.5, "Impuestos de ocupación", "Pendiente", "Black House"},
	}
	for r, row := range data {
		for c, val := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			_ = f.SetCellValue(sheet, cell, val)
		}
	}

	if err := f.SaveAs(out); err != nil {
		panic(err)
	}
	fmt.Println("wrote", out)
}
