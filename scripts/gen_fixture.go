//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/xuri/excelize/v2"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	out := filepath.Join(root, "testdata", "sample-cbv.xlsx")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		panic(err)
	}

	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	headers := []string{
		"Código de confirmación",
		"Fecha de inicio",
		"Fecha de salida",
		"Noches",
		"Valor pagado por el huésped",
		"Huésped",
	}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}

	data := [][]any{
		{"HMABCD1234", "2025-11-01", "2025-11-05", 4, 320.50, "Ana Pérez"},
		{"HMXYZ98765", "2025-12-10", "2025-12-12", 2, 180, "Luis Mora"},
		{"HM777AAA11", "2026-01-03", "2026-01-10", 7, 910.75, "María Sol"},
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
