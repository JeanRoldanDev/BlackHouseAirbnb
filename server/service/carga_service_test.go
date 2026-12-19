package service_test

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/repository"
	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/service"
)

func newTestService(t *testing.T) *service.CargaService {
	t.Helper()
	db, err := repository.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	return service.NewCargaService(
		repository.NewCargaRepository(db),
		repository.NewTransaccionRepository(db),
		repository.NewProximoRepository(db),
		repository.NewTxRunner(db),
	)
}

func TestRegistrarCSVDedupesByReservationCode(t *testing.T) {
	svc := newTestService(t)
	hoy := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)

	first := strings.NewReader(`Código de confirmación,Fecha de inicio,Fecha de salida,Noches,Valor pagado por el huésped,Huésped,Tarifa por servicio,Tarifa de limpieza,Tarifa por mascotas
HMA,12/05/2026,12/08/2026,3,420,Diego,12.6,45,0
HMB,12/02/2026,12/06/2026,4,680,Valeria,20.4,45,35
HMA,12/01/2026,12/02/2026,1,10,Otro,0,0,0
`)
	got, err := svc.RegistrarCSV(first, hoy)
	if err != nil {
		t.Fatal(err)
	}
	if got.Carga.NumeroReservas != 2 {
		t.Fatalf("reservas nuevas = %d, want 2", got.Carga.NumeroReservas)
	}
	if got.Carga.Fecha != "2026-12-11" {
		t.Fatalf("fecha = %s", got.Carga.Fecha)
	}
	if math.Abs(got.Carga.Total-1100) > 0.001 {
		t.Fatalf("total = %v, want 1100 (solo el monto, sin limpieza ni mascota)", got.Carga.Total)
	}
	if math.Abs(got.Transacciones[0].Total-420) > 0.001 || got.Transacciones[0].TarifaServicio != 12.6 || got.Transacciones[0].TarifaLimpieza != 45 {
		t.Fatalf("HMA total = %v servicio = %v limpieza = %v, want 420, 12.6 y 45", got.Transacciones[0].Total, got.Transacciones[0].TarifaServicio, got.Transacciones[0].TarifaLimpieza)
	}
	if got.Transacciones[1].TarifaMascota != 35 || math.Abs(got.Transacciones[1].Total-680) > 0.001 {
		t.Fatalf("HMB mascota = %v total = %v, want 35 y 680", got.Transacciones[1].TarifaMascota, got.Transacciones[1].Total)
	}
	if got.Omitidas != 1 {
		t.Fatalf("omitidas = %d, want 1", got.Omitidas)
	}

	second := strings.NewReader(`Código de confirmación,Fecha de inicio,Monto
HMB,11/01/2026,999
HMC,11/02/2026,100.5
`)
	again, err := svc.RegistrarCSV(second, hoy)
	if err != nil {
		t.Fatal(err)
	}
	if again.Carga.NumeroReservas != 1 || again.Carga.Total != 100.5 {
		t.Fatalf("segunda carga = %+v, want 1 reserva y total 100.5", again.Carga)
	}

	all, err := svc.ListTransacciones()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("transacciones = %d, want 3", len(all))
	}
	if all[0].Type != "reservation" {
		t.Fatalf("type = %s, want reservation", all[0].Type)
	}
	if all[0].CodigoReserva != "HMC" || all[0].FechaInicio != "2026-11-02" {
		t.Fatalf("primera = %s %s, want HMC 2026-11-02 (fecha_inicio asc)", all[0].CodigoReserva, all[0].FechaInicio)
	}
	if all[2].CodigoReserva != "HMA" || all[2].FechaInicio != "2026-12-05" || all[2].FechaSalida != "2026-12-08" {
		t.Fatalf("última = %s %s–%s, want HMA 2026-12-05–2026-12-08", all[2].CodigoReserva, all[2].FechaInicio, all[2].FechaSalida)
	}
	cargas, err := svc.ListCargas()
	if err != nil {
		t.Fatal(err)
	}
	if len(cargas) != 2 {
		t.Fatalf("cargas = %d, want 2", len(cargas))
	}
}

func TestRegistrarCSVKeepsResolutionWithSameCode(t *testing.T) {
	svc := newTestService(t)
	hoy := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	body := strings.NewReader(`Código de confirmación,Fecha de inicio,Tipo,Huésped,Monto,Total
HM5RBBZBWB,11/07/2026,Reservación,Daysa Guagua,21.80,23.80
HM5RBBZBWB,11/07/2026,Pago de la resolución,Daysa Guagua,65,65
HM5RBBZBWB,11/08/2026,Pago de la resolución,Daysa Guagua,10,10
`)
	got, err := svc.RegistrarCSV(body, hoy)
	if err != nil {
		t.Fatal(err)
	}
	if got.Carga.NumeroReservas != 2 || got.Omitidas != 1 {
		t.Fatalf("nuevas=%d omitidas=%d, want 2 y 1", got.Carga.NumeroReservas, got.Omitidas)
	}
	if math.Abs(got.Carga.Total-86.80) > 0.001 {
		t.Fatalf("total = %v, want 86.80", got.Carga.Total)
	}

	all, err := svc.ListTransacciones()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("transacciones = %d, want 2", len(all))
	}
	var reservation, resolution bool
	for _, row := range all {
		if row.CodigoReserva != "HM5RBBZBWB" || row.Huesped != "Daysa Guagua" {
			t.Fatalf("fila inesperada: %+v", row)
		}
		if row.Type == "reservation" && row.Total == 21.80 {
			reservation = true
		}
		if row.Type == "resolution" && row.Total == 65 {
			resolution = true
		}
	}
	if !reservation || !resolution {
		t.Fatalf("falta reservation o resolution de 65: %+v", all)
	}

	again, err := svc.RegistrarCSV(strings.NewReader(`Código de confirmación,Fecha de inicio,Tipo,Monto,Total
HM5RBBZBWB,11/07/2026,Reservación,21.80,23.80
HM5RBBZBWB,11/07/2026,Pago de la resolución,65,65
`), hoy)
	if err != nil {
		t.Fatal(err)
	}
	if again.Carga.NumeroReservas != 0 || again.Omitidas != 2 {
		t.Fatalf("segunda carga nuevas=%d omitidas=%d, want 0 y 2", again.Carga.NumeroReservas, again.Omitidas)
	}
}

func TestReemplazarProximosReplacesOnlyThatTable(t *testing.T) {
	svc := newTestService(t)
	hoy := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)

	_, err := svc.RegistrarCSV(strings.NewReader(`Código de confirmación,Fecha de inicio,Monto
HMA,12/05/2026,420
`), hoy)
	if err != nil {
		t.Fatal(err)
	}

	first, err := svc.ReemplazarProximos(strings.NewReader(`Código de confirmación,Fecha de inicio,Tipo,Huésped,Monto
HMB,12/02/2026,Reservación,Valeria,680
HMB,12/01/2026,Reservación,Otro,10
HMC,11/02/2026,Pago de la resolución,Daysa,65
`))
	if err != nil {
		t.Fatal(err)
	}
	// Pending snapshot keeps every parsed row (including same code twice).
	if len(first.Proximos) != 3 || first.Omitidas != 0 {
		t.Fatalf("proximos=%d omitidas=%d, want 3 y 0", len(first.Proximos), first.Omitidas)
	}
	foundResolution := false
	for _, row := range first.Proximos {
		if row.CodigoReserva == "HMC" && row.Type == "resolution" && row.Total == 65 {
			foundResolution = true
		}
	}
	if !foundResolution {
		t.Fatalf("proximos = %+v, want HMC resolution 65", first.Proximos)
	}

	stored, err := svc.ListTransacciones()
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) != 1 || stored[0].CodigoReserva != "HMA" {
		t.Fatalf("transacciones = %+v, want solo HMA", stored)
	}
	cargas, err := svc.ListCargas()
	if err != nil {
		t.Fatal(err)
	}
	if len(cargas) != 1 {
		t.Fatalf("cargas = %d, want 1", len(cargas))
	}

	second, err := svc.ReemplazarProximos(strings.NewReader(`Código de confirmación,Fecha de inicio,Monto
HMD,11/03/2026,15
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Proximos) != 1 || second.Proximos[0].CodigoReserva != "HMD" {
		t.Fatalf("reemplazo = %+v, want solo HMD", second.Proximos)
	}
	listed, err := svc.ListProximos()
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].CodigoReserva != "HMD" {
		t.Fatalf("tabla proximos = %+v, want solo HMD", listed)
	}

	if _, err := svc.ReemplazarProximos(strings.NewReader("esto no es un csv valido")); err == nil {
		t.Fatal("csv inválido debería fallar")
	}
	kept, err := svc.ListProximos()
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 1 || kept[0].CodigoReserva != "HMD" {
		t.Fatalf("después del csv inválido = %+v, want HMD", kept)
	}
}

func TestReemplazarProximosUsesTotalWhenAmountIsEmpty(t *testing.T) {
	svc := newTestService(t)

	got, err := svc.ReemplazarProximos(strings.NewReader(`Código de confirmación,Fecha de inicio,Monto,Total
HME,12/01/2026,,40.50
HMF,12/02/2026,10,99
`))
	if err != nil {
		t.Fatal(err)
	}
	byCode := map[string]float64{}
	for _, row := range got.Proximos {
		byCode[row.CodigoReserva] = row.ValorPagado
		if math.Abs(row.Total-row.ValorPagado) > 0.001 {
			t.Fatalf("%s total %v, want the host amount %v", row.CodigoReserva, row.Total, row.ValorPagado)
		}
	}
	if math.Abs(byCode["HME"]-40.50) > 0.001 {
		t.Fatalf("HME = %v, want 40.50 from Total because Monto is empty", byCode["HME"])
	}
	if math.Abs(byCode["HMF"]-10) > 0.001 {
		t.Fatalf("HMF = %v, want 10 from Monto, not Total 99", byCode["HMF"])
	}

	paidOut, err := svc.ReemplazarProximos(strings.NewReader(`Código de confirmación,Fecha de inicio,Amount,Paid out
HMG,12/03/2026,,15.25
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(paidOut.Proximos) != 1 || math.Abs(paidOut.Proximos[0].ValorPagado-15.25) > 0.001 {
		t.Fatalf("HMG = %+v, want 15.25 from Paid out", paidOut.Proximos)
	}
}

func TestReemplazarProximosPendingFixtureKeepsAllRows(t *testing.T) {
	svc := newTestService(t)
	path := filepath.Join("..", "..", "testdata", "airbnb-pending.csv")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.ReemplazarProximos(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if got.SheetDataRows != 6 || got.Skipped != 0 || len(got.Proximos) != 6 {
		t.Fatalf("file=%d skipped=%d db=%d, want 6/0/6", got.SheetDataRows, got.Skipped, len(got.Proximos))
	}
	listed, err := svc.ListProximos()
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 6 {
		t.Fatalf("list proximos=%d, want 6", len(listed))
	}
	types := map[string]int{}
	for _, row := range listed {
		types[row.Type]++
	}
	if types["reservation"] != 4 || types["Ajuste de resolución"] != 1 || types["Impuestos de ocupación"] != 1 {
		t.Fatalf("types=%v", types)
	}
}
