package parser

import (
	"strings"
	"testing"
)

func TestParseCSVEmptyAmountUsesTotal(t *testing.T) {
	csv := `Código de confirmación,Fecha de llegada,Huésped,Monto,Total,Tipo,Estado
HM1,2026-12-05,Diego,420,477.6,Reserva,Confirmada
HM2,2026-12-03,Valeria,,-45,Ajuste de resolución,Confirmada
,2026-12-01,—,,28.5,Impuestos de ocupación,Pendiente
,,TOTAL,,100,,
`
	res, err := ParseCSVDetailed(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("ParseCSVDetailed: %v", err)
	}
	if res.SheetDataRows != 4 {
		t.Fatalf("sheetDataRows=%d, want 4", res.SheetDataRows)
	}
	if res.Skipped != 1 {
		t.Fatalf("skipped=%d, want 1 (TOTAL)", res.Skipped)
	}
	if len(res.Rows) != 3 {
		t.Fatalf("rows=%d, want 3", len(res.Rows))
	}
	byCode := map[string]Row{}
	for _, r := range res.Rows {
		byCode[r.CodigoReserva+"|"+r.Type] = r
	}
	if byCode["HM2|Ajuste de resolución"].ValorPagado != -45 {
		t.Fatalf("empty Monto should use Total: %+v", byCode["HM2|Ajuste de resolución"])
	}
	tax := byCode["—|Impuestos de ocupación"]
	if tax.ValorPagado != 28.5 || tax.Estado != "Pendiente" {
		t.Fatalf("tax row = %+v", tax)
	}
}

func TestParseCSVRealisticPendingKeepsAllTipos(t *testing.T) {
	csv := `Confirmation code,Fecha de llegada,Guest,Amount,Paid out,Type,Estado
HM1,2026-12-05,Diego,420,477.6,Reservation,Confirmada
HM2,2026-12-02,Valeria,680,780.4,Reservation,Confirmada
HM2,2026-12-03,Valeria,,-45,Resolution Adjustment,Confirmada
,2026-12-01,,,28.5,Occupancy taxes,Pendiente
HM3,2026-11-20,Luis,0,0,Cancellation,Cancelada
,,TOTAL,,1241.5,,
`
	res, err := ParseCSVDetailed(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("ParseCSVDetailed: %v", err)
	}
	if len(res.Rows) != 5 {
		t.Fatalf("want 5 transactions, got %d (skipped=%d sheet=%d)", len(res.Rows), res.Skipped, res.SheetDataRows)
	}
	types := map[string]int{}
	for _, r := range res.Rows {
		types[r.Type]++
	}
	if types["reservation"] != 2 {
		t.Errorf("reservation count=%d", types["reservation"])
	}
	if types["Resolution Adjustment"] != 1 {
		t.Errorf("missing Resolution Adjustment: %v", types)
	}
	if types["Occupancy taxes"] != 1 {
		t.Errorf("missing Occupancy taxes: %v", types)
	}
	if types["Cancellation"] != 1 {
		t.Errorf("missing Cancellation: %v", types)
	}
}
