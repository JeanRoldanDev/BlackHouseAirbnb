package repository

import (
	"fmt"

	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Open connects with GORM's SQLite driver and creates carga / transacciones.
// GORM supports SQLite through gorm.io/driver/sqlite.
func Open(path string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("abrir sqlite: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("conexión sqlite: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&model.Carga{}, &model.Transaccion{}, &model.Proximo{}); err != nil {
		return nil, fmt.Errorf("migrar tablas: %w", err)
	}
	if err := db.Exec(`UPDATE transacciones SET type = ? WHERE type IS NULL OR type = ''`, model.TypeReservation).Error; err != nil {
		return nil, fmt.Errorf("rellenar type: %w", err)
	}
	// Older databases unique'd codigo_reserva alone, which blocks a resolution
	// that shares the reservation code. Uniqueness is now (codigo_reserva, type).
	if err := db.Exec(`DROP INDEX IF EXISTS idx_transacciones_codigo_reserva`).Error; err != nil {
		return nil, fmt.Errorf("quitar índice único viejo: %w", err)
	}
	// Próximos is a full-file snapshot: drop the old unique (codigo, type) so
	// every pending row can be stored (Ajuste + Reserva sharing a code, etc.).
	if err := db.Exec(`DROP INDEX IF EXISTS idx_proximos_codigo_type`).Error; err != nil {
		return nil, fmt.Errorf("quitar índice único de próximos: %w", err)
	}
	return db, nil
}
