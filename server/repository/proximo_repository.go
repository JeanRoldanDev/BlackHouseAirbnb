package repository

import (
	"github.com/JeanRoldanDev/BlackHouseAirbnb/server/model"
	"gorm.io/gorm"
)

// ProximoRepository persists the temporary Próximos table.
type ProximoRepository struct {
	db *gorm.DB
}

func NewProximoRepository(db *gorm.DB) *ProximoRepository {
	return &ProximoRepository{db: db}
}

// DeleteAll removes every row. The table itself stays.
func (r *ProximoRepository) DeleteAll() error {
	return r.db.Exec("DELETE FROM proximos").Error
}

func (r *ProximoRepository) CreateMany(rows []model.Proximo) ([]model.Proximo, error) {
	if len(rows) == 0 {
		return []model.Proximo{}, nil
	}
	err := r.db.Create(&rows).Error
	return rows, err
}

func (r *ProximoRepository) List() ([]model.Proximo, error) {
	var items []model.Proximo
	err := r.db.Order("fecha_inicio asc").Find(&items).Error
	if items == nil {
		items = []model.Proximo{}
	}
	return items, err
}
