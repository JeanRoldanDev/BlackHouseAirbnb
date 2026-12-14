package repository

import (
	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/model"
	"gorm.io/gorm"
)

// TransaccionRepository persists reservation rows.
type TransaccionRepository struct {
	db *gorm.DB
}

func NewTransaccionRepository(db *gorm.DB) *TransaccionRepository {
	return &TransaccionRepository{db: db}
}

func (r *TransaccionRepository) CreateMany(rows []model.Transaccion) ([]model.Transaccion, error) {
	if len(rows) == 0 {
		return []model.Transaccion{}, nil
	}
	err := r.db.Create(&rows).Error
	return rows, err
}

func (r *TransaccionRepository) List() ([]model.Transaccion, error) {
	var items []model.Transaccion
	err := r.db.Order("fecha_inicio asc").Find(&items).Error
	if items == nil {
		items = []model.Transaccion{}
	}
	return items, err
}

// ExistingCodeTypes returns keys "code\x00type" already stored for those codes.
func (r *TransaccionRepository) ExistingCodeTypes(codes []string) (map[string]struct{}, error) {
	found := map[string]struct{}{}
	if len(codes) == 0 {
		return found, nil
	}
	var stored []model.Transaccion
	err := r.db.Model(&model.Transaccion{}).
		Select("codigo_reserva", "type").
		Where("codigo_reserva IN ?", codes).
		Find(&stored).Error
	if err != nil {
		return nil, err
	}
	for _, row := range stored {
		found[row.CodigoReserva+"\x00"+row.Type] = struct{}{}
	}
	return found, nil
}
