package service

import (
	"errors"
	"fmt"
	"io"
	"math"
	"time"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/model"
	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/parser"
	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/repository"
)

// ErrArchivoInvalido marks a CSV the client can fix.
var ErrArchivoInvalido = errors.New("archivo inválido")

// Result is what one CSV upload stored.
type Result struct {
	Carga         model.Carga
	Transacciones []model.Transaccion
	Omitidas      int
}

// ProximosResult is the replacement snapshot stored for the Próximos panel.
type ProximosResult struct {
	Proximos []model.Proximo
	Omitidas int
}

// CargaService holds the upload rules. Repositories are injected.
type CargaService struct {
	cargas        *repository.CargaRepository
	transacciones *repository.TransaccionRepository
	proximos      *repository.ProximoRepository
	tx            repository.TxRunner
}

func NewCargaService(
	cargas *repository.CargaRepository,
	transacciones *repository.TransaccionRepository,
	proximos *repository.ProximoRepository,
	tx repository.TxRunner,
) *CargaService {
	return &CargaService{
		cargas:        cargas,
		transacciones: transacciones,
		proximos:      proximos,
		tx:            tx,
	}
}

// RegistrarCSV stores a carga for today and only the reservation codes that are not already in transacciones.
// NumeroReservas and Total use those new rows only. Each row total is its monto.
func (s *CargaService) RegistrarCSV(r io.Reader, hoy time.Time) (Result, error) {
	rows, err := parser.ParseCSV(r)
	if err != nil {
		return Result{}, fmt.Errorf("%w: %s", ErrArchivoInvalido, err.Error())
	}

	var result Result
	err = s.tx.Run(func(repos repository.Repos) error {
		codes := make([]string, 0, len(rows))
		for _, row := range rows {
			codes = append(codes, row.CodigoReserva)
		}
		existing, err := repos.Transacciones.ExistingCodeTypes(codes)
		if err != nil {
			return err
		}

		seen := map[string]struct{}{}
		fresh := make([]parser.Row, 0, len(rows))
		omitted := 0
		for _, row := range rows {
			key := codeTypeKey(row.CodigoReserva, row.Type)
			if _, dup := seen[key]; dup {
				omitted++
				continue
			}
			seen[key] = struct{}{}
			if _, exists := existing[key]; exists {
				omitted++
				continue
			}
			fresh = append(fresh, row)
		}

		var total float64
		for _, row := range fresh {
			total += row.Total
		}
		total = math.Round(total*100) / 100

		carga := &model.Carga{
			NumeroReservas: len(fresh),
			Fecha:          hoy.Format("2006-01-02"),
			Total:          total,
		}
		if err := repos.Cargas.Create(carga); err != nil {
			return err
		}

		saved := make([]model.Transaccion, 0, len(fresh))
		for _, row := range fresh {
			saved = append(saved, model.Transaccion{
				CargaID:        carga.ID,
				CodigoReserva:  row.CodigoReserva,
				Type:           row.Type,
				FechaInicio:    row.FechaInicio,
				FechaSalida:    row.FechaSalida,
				Noches:         row.Noches,
				ValorPagado:    row.ValorPagado,
				TarifaServicio: row.TarifaServicio,
				TarifaLimpieza: row.TarifaLimpieza,
				TarifaMascota:  row.TarifaMascota,
				IngresosBrutos: row.IngresosBrutos,
				Huesped:        row.Huesped,
				Total:          row.Total,
			})
		}
		saved, err = repos.Transacciones.CreateMany(saved)
		if err != nil {
			return err
		}
		result = Result{Carga: *carga, Transacciones: saved, Omitidas: omitted}
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

func codeTypeKey(code, typ string) string {
	if typ == "" {
		typ = model.TypeReservation
	}
	return code + "\x00" + typ
}

func (s *CargaService) ListCargas() ([]model.Carga, error) {
	return s.cargas.List()
}

func (s *CargaService) ListTransacciones() ([]model.Transaccion, error) {
	return s.transacciones.List()
}

// ReemplazarProximos wipes the proximos table and stores this CSV there.
// It does not create a carga and does not write to transacciones.
// A second row with the same code and type in the file is skipped.
func (s *CargaService) ReemplazarProximos(r io.Reader) (ProximosResult, error) {
	rows, err := parser.ParseCSV(r)
	if err != nil {
		return ProximosResult{}, fmt.Errorf("%w: %s", ErrArchivoInvalido, err.Error())
	}

	seen := map[string]struct{}{}
	fresh := make([]parser.Row, 0, len(rows))
	omitted := 0
	for _, row := range rows {
		key := codeTypeKey(row.CodigoReserva, row.Type)
		if _, dup := seen[key]; dup {
			omitted++
			continue
		}
		seen[key] = struct{}{}
		fresh = append(fresh, row)
	}

	saved := make([]model.Proximo, 0, len(fresh))
	for _, row := range fresh {
		saved = append(saved, model.Proximo{
			CargaID:        0,
			CodigoReserva:  row.CodigoReserva,
			Type:           row.Type,
			FechaInicio:    row.FechaInicio,
			FechaSalida:    row.FechaSalida,
			Noches:         row.Noches,
			ValorPagado:    row.ValorPagado,
			TarifaServicio: row.TarifaServicio,
			TarifaLimpieza: row.TarifaLimpieza,
			TarifaMascota:  row.TarifaMascota,
			IngresosBrutos: row.IngresosBrutos,
			Huesped:        row.Huesped,
			Total:          row.Total,
		})
	}

	var result ProximosResult
	err = s.tx.Run(func(repos repository.Repos) error {
		if err := repos.Proximos.DeleteAll(); err != nil {
			return err
		}
		stored, err := repos.Proximos.CreateMany(saved)
		if err != nil {
			return err
		}
		result = ProximosResult{Proximos: stored, Omitidas: omitted}
		return nil
	})
	if err != nil {
		return ProximosResult{}, err
	}
	return result, nil
}

func (s *CargaService) ListProximos() ([]model.Proximo, error) {
	return s.proximos.List()
}
