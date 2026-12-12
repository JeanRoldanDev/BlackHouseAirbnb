package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/internal/models"

	_ "modernc.org/sqlite"
)

// Store wraps the SQLite connection and schema helpers.
type Store struct {
	DB *sql.DB
}

// Open opens (or creates) the SQLite database and ensures tables exist.
func Open(path string) (*Store, error) {
	database, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if _, err := database.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}
	store := &Store{DB: database}
	if err := store.Migrate(); err != nil {
		_ = database.Close()
		return nil, err
	}
	return store, nil
}

// Migrate creates loadups, reservas, and proximas tables when missing.
func (s *Store) Migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS loadups (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	uploaded_at TEXT NOT NULL,
	file_name TEXT NOT NULL,
	reservation_count INTEGER NOT NULL,
	file_total REAL NOT NULL
);

CREATE TABLE IF NOT EXISTS reservas (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	loadup_id INTEGER NOT NULL,
	start_date TEXT NOT NULL,
	end_date TEXT NOT NULL,
	stay_days INTEGER NOT NULL,
	reservation_number TEXT NOT NULL,
	amount_paid REAL NOT NULL,
	FOREIGN KEY (loadup_id) REFERENCES loadups(id)
);

CREATE TABLE IF NOT EXISTS proximas (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date TEXT NOT NULL,
	reservation_code TEXT NOT NULL,
	guest TEXT NOT NULL,
	amount REAL NOT NULL,
	service_fee REAL NOT NULL,
	cleaning_fee REAL NOT NULL,
	pet_fee REAL NOT NULL,
	total REAL NOT NULL,
	transaction_type TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT ''
);
`
	if _, err := s.DB.Exec(schema); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}
	if err := s.ensureProximasColumns("transaction_type", "status"); err != nil {
		return err
	}
	return nil
}

// ensureProximasColumns adds missing columns for DBs created before those fields existed.
func (s *Store) ensureProximasColumns(names ...string) error {
	rows, err := s.DB.Query(`PRAGMA table_info(proximas)`)
	if err != nil {
		return fmt.Errorf("pragma proximas: %w", err)
	}
	defer rows.Close()
	have := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return fmt.Errorf("scan pragma: %w", err)
		}
		have[name] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, name := range names {
		if have[name] {
			continue
		}
		q := fmt.Sprintf(`ALTER TABLE proximas ADD COLUMN %s TEXT NOT NULL DEFAULT ''`, name)
		if _, err := s.DB.Exec(q); err != nil {
			return fmt.Errorf("add %s: %w", name, err)
		}
	}
	return nil
}

// InsertLoadupWithReservas inserts one loadup and its reservas in a transaction.
// Reservas are append-only; this package exposes no update or delete for them.
func (s *Store) InsertLoadupWithReservas(fileName string, rows []models.ParsedReservation) (*models.Loadup, []models.Reserva, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var total float64
	for _, row := range rows {
		total += row.AmountPaid
	}
	uploadedAt := time.Now().UTC().Format(time.RFC3339)

	res, err := tx.Exec(
		`INSERT INTO loadups (uploaded_at, file_name, reservation_count, file_total) VALUES (?, ?, ?, ?)`,
		uploadedAt, fileName, len(rows), total,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("insert loadup: %w", err)
	}
	loadupID, err := res.LastInsertId()
	if err != nil {
		return nil, nil, fmt.Errorf("loadup id: %w", err)
	}

	insertReserva, err := tx.Prepare(
		`INSERT INTO reservas (loadup_id, start_date, end_date, stay_days, reservation_number, amount_paid)
		 VALUES (?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("prepare reserva insert: %w", err)
	}
	defer insertReserva.Close()

	saved := make([]models.Reserva, 0, len(rows))
	for _, row := range rows {
		r, err := insertReserva.Exec(
			loadupID, row.StartDate, row.EndDate, row.StayDays, row.ReservationNumber, row.AmountPaid,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("insert reserva: %w", err)
		}
		id, err := r.LastInsertId()
		if err != nil {
			return nil, nil, fmt.Errorf("reserva id: %w", err)
		}
		saved = append(saved, models.Reserva{
			ID:                id,
			LoadupID:          loadupID,
			StartDate:         row.StartDate,
			EndDate:           row.EndDate,
			StayDays:          row.StayDays,
			ReservationNumber: row.ReservationNumber,
			AmountPaid:        row.AmountPaid,
		})
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, fmt.Errorf("commit: %w", err)
	}

	return &models.Loadup{
		ID:               loadupID,
		UploadedAt:       uploadedAt,
		FileName:         fileName,
		ReservationCount: len(rows),
		FileTotal:        total,
	}, saved, nil
}

// ListLoadups returns all loadups newest first.
func (s *Store) ListLoadups() ([]models.Loadup, error) {
	rows, err := s.DB.Query(
		`SELECT id, uploaded_at, file_name, reservation_count, file_total
		 FROM loadups ORDER BY id DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list loadups: %w", err)
	}
	defer rows.Close()

	var out []models.Loadup
	for rows.Next() {
		var item models.Loadup
		if err := rows.Scan(&item.ID, &item.UploadedAt, &item.FileName, &item.ReservationCount, &item.FileTotal); err != nil {
			return nil, fmt.Errorf("scan loadup: %w", err)
		}
		out = append(out, item)
	}
	if out == nil {
		out = []models.Loadup{}
	}
	return out, rows.Err()
}

// ListReservas returns all reservas newest loadup first, then by id.
func (s *Store) ListReservas() ([]models.Reserva, error) {
	rows, err := s.DB.Query(
		`SELECT id, loadup_id, start_date, end_date, stay_days, reservation_number, amount_paid
		 FROM reservas ORDER BY loadup_id DESC, id ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list reservas: %w", err)
	}
	defer rows.Close()

	var out []models.Reserva
	for rows.Next() {
		var item models.Reserva
		if err := rows.Scan(
			&item.ID, &item.LoadupID, &item.StartDate, &item.EndDate,
			&item.StayDays, &item.ReservationNumber, &item.AmountPaid,
		); err != nil {
			return nil, fmt.Errorf("scan reserva: %w", err)
		}
		out = append(out, item)
	}
	if out == nil {
		out = []models.Reserva{}
	}
	return out, rows.Err()
}

// ReplaceProximas deletes every row in proximas, then inserts the pending file rows.
// Does not touch loadups/reservas (paid / Carga / Pagado data).
func (s *Store) ReplaceProximas(rows []models.ParsedProxima) ([]models.Proxima, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM proximas`); err != nil {
		return nil, fmt.Errorf("delete proximas: %w", err)
	}

	insert, err := tx.Prepare(
		`INSERT INTO proximas (date, reservation_code, guest, amount, service_fee, cleaning_fee, pet_fee, total, transaction_type, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return nil, fmt.Errorf("prepare proximas insert: %w", err)
	}
	defer insert.Close()

	saved := make([]models.Proxima, 0, len(rows))
	for _, row := range rows {
		txType := row.TransactionType
		if txType == "" {
			txType = "Reserva"
		}
		r, err := insert.Exec(
			row.Date, row.ReservationCode, row.Guest,
			row.Amount, row.ServiceFee, row.CleaningFee, row.PetFee, row.Total, txType, row.Status,
		)
		if err != nil {
			return nil, fmt.Errorf("insert proxima: %w", err)
		}
		id, err := r.LastInsertId()
		if err != nil {
			return nil, fmt.Errorf("proxima id: %w", err)
		}
		saved = append(saved, models.Proxima{
			ID:              id,
			Date:            row.Date,
			ReservationCode: row.ReservationCode,
			Guest:           row.Guest,
			Amount:          row.Amount,
			ServiceFee:      row.ServiceFee,
			CleaningFee:     row.CleaningFee,
			PetFee:          row.PetFee,
			Total:           row.Total,
			TransactionType: txType,
			Status:          row.Status,
		})
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return saved, nil
}

// ListProximas returns all pending rows newest-first by date, then id.
func (s *Store) ListProximas() ([]models.Proxima, error) {
	rows, err := s.DB.Query(
		`SELECT id, date, reservation_code, guest, amount, service_fee, cleaning_fee, pet_fee, total, transaction_type, status
		 FROM proximas ORDER BY date DESC, id ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list proximas: %w", err)
	}
	defer rows.Close()

	var out []models.Proxima
	for rows.Next() {
		var item models.Proxima
		if err := rows.Scan(
			&item.ID, &item.Date, &item.ReservationCode, &item.Guest,
			&item.Amount, &item.ServiceFee, &item.CleaningFee, &item.PetFee, &item.Total,
			&item.TransactionType, &item.Status,
		); err != nil {
			return nil, fmt.Errorf("scan proxima: %w", err)
		}
		out = append(out, item)
	}
	if out == nil {
		out = []models.Proxima{}
	}
	return out, rows.Err()
}

// CountReservas returns the number of paid reservation rows (for isolation checks).
func (s *Store) CountReservas() (int, error) {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM reservas`).Scan(&n)
	return n, err
}
